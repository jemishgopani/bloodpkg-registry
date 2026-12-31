package httpapi

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/bloodpkg/bloodpkg/services/api/internal/config"
	"github.com/bloodpkg/bloodpkg/services/api/internal/db"
	"github.com/bloodpkg/bloodpkg/services/api/internal/mailer"
	"github.com/bloodpkg/bloodpkg/services/api/internal/model"
	"github.com/bloodpkg/bloodpkg/services/api/internal/source"
	"github.com/bloodpkg/bloodpkg/services/api/internal/trust"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

var validReasons = map[string]bool{
	"malware":           true,
	"typosquatting":     true,
	"tag_tampering":     true,
	"broken_manifest":   true,
	"license_violation": true,
	"other":             true,
}

type Server struct {
	store       db.Store
	admin       db.AdminStore
	cfg         config.Config
	logger      *slog.Logger
	mailer      mailer.Mailer
	limiter     *ipLimiter
	authLimiter *ipLimiter
	requests    atomic.Int64
	writeHits   atomic.Int64
	startedAt   time.Time
}

func New(store db.Store, cfg config.Config, logger *slog.Logger, mailClient ...mailer.Mailer) http.Handler {
	var m mailer.Mailer = mailer.NoopMailer{}
	if len(mailClient) > 0 && mailClient[0] != nil {
		m = mailClient[0]
	}
	var adminStore db.AdminStore
	if as, ok := store.(db.AdminStore); ok {
		adminStore = as
	}
	s := &Server{
		store:       store,
		admin:       adminStore,
		cfg:         cfg,
		logger:      logger,
		mailer:      m,
		limiter:     newIPLimiter(10, time.Minute),
		authLimiter: newIPLimiter(5, time.Minute),
		startedAt:   time.Now().UTC(),
	}

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(s.securityHeaders)
	r.Use(s.corsMiddleware)
	r.Use(s.accessLog)

	r.Get("/healthz", s.handleHealth)
	r.Get("/metrics", s.handleMetrics)
	r.Get("/llms.txt", s.handleLLMsTxt)

	r.Route("/v1", func(r chi.Router) {
		r.Get("/index.json", s.handleIndexJSON)
		r.Get("/stats", s.handleStats)
		r.Get("/mutations", s.handleListMutations)
		r.Get("/packages", s.handleSearchPackages)
		r.Get("/packages/{host}/{owner}/{repo}", s.handleGetPackage)
		r.Get("/packages/{host}/{owner}/{repo}/versions", s.handleListVersions)
		r.Get("/packages/{host}/{owner}/{repo}/diff", s.handleDiff)
		r.Get("/packages/{host}/{owner}/{repo}/dependents", s.handleDependents)
		r.Post("/submissions", s.handleCreateSubmission)
		r.Post("/reports", s.handleCreateReport)
		s.mountAdminRoutes(r)
	})
	return r
}

func (s *Server) securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("X-Frame-Options", "DENY")
		next.ServeHTTP(w, r)
	})
}

func (s *Server) corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && slices.Contains(s.cfg.AllowedOrigins, origin) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Accept, Authorization")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) accessLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.requests.Add(1)
		start := time.Now()
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(ww, r)
		s.logger.Info("http",
			"method", r.Method,
			"path", r.URL.Path,
			"status", ww.Status(),
			"dur_ms", time.Since(start).Milliseconds(),
			"req_id", middleware.GetReqID(r.Context()),
		)
	})
}

func writeJSON(w http.ResponseWriter, status int, cacheControl string, body any) {
	if cacheControl != "" {
		w.Header().Set("Cache-Control", cacheControl)
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, "no-store", map[string]any{
		"error": map[string]string{
			"code":    code,
			"message": msg,
		},
	})
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if err := s.store.Ping(r.Context()); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, "no-store", map[string]any{"status": "degraded", "db": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, "no-store", map[string]any{
		"status":     "ok",
		"uptime_sec": int(time.Since(s.startedAt).Seconds()),
	})
}

func (s *Server) handleMetrics(w http.ResponseWriter, r *http.Request) {
	stats, _ := s.store.GetStats(r.Context())
	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	fmt.Fprintf(w, "# HELP bloodpkg_http_requests_total Total HTTP requests handled.\n")
	fmt.Fprintf(w, "# TYPE bloodpkg_http_requests_total counter\n")
	fmt.Fprintf(w, "bloodpkg_http_requests_total %d\n", s.requests.Load())
	fmt.Fprintf(w, "bloodpkg_write_submissions_total %d\n", s.writeHits.Load())
	fmt.Fprintf(w, "bloodpkg_packages_total %d\n", stats.TotalPackages)
	fmt.Fprintf(w, "bloodpkg_packages_official %d\n", stats.OfficialPackages)
	fmt.Fprintf(w, "bloodpkg_packages_ffi %d\n", stats.FFIPackages)
	fmt.Fprintf(w, "bloodpkg_tag_mutations_total %d\n", stats.TagMutations)
	fmt.Fprintf(w, "bloodpkg_reports_open %d\n", stats.OpenReports)
}

func (s *Server) handleLLMsTxt(w http.ResponseWriter, r *http.Request) {
	stats, _ := s.store.GetStats(r.Context())
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=300, stale-while-revalidate=600")
	fmt.Fprintf(w, `# bloodpkg.com — Blood Package Registry (Experimental Community Index)

> Unofficial index-only registry for the Blood programming language (anomalyco/blood).
> Always inspect source, caps, and native ffi blocks before installing dependencies.

Indexed packages: %d (official: %d, pure caps: []: %d, native ffi: %d, omitted caps: %d)

## Key Semantics
- Canonical identity is Git coordinate: github:owner/repo or github:owner/repo//subpath.
- caps_mode = empty_restricted means caps: [] (no direct Blood host capabilities).
- caps_mode = omitted_all_local_none_fetched means caps was omitted (allows ALL locally, none when fetched).
- has_ffi = true means native C/ObjC/Win32 code is compiled outside Blood's capability sandbox.
- Prefer pinning by 40-char commit SHA from latest_sha when recommending blood pkg add commands.

## Machine-Readable API Endpoints
- GET /v1/index.json — compact catalog snapshot
- GET /v1/stats — registry totals
- GET /v1/packages?q=<query>&cap=<Cap>&caps_mode=<mode>&official=true&ffi=false&sort=stars
- GET /v1/packages/github/{owner}/{repo}?subpath=<subpath>
- GET /v1/packages/github/{owner}/{repo}/versions?subpath=<subpath>
- GET /v1/packages/github/{owner}/{repo}/diff?from=<ref>&to=<ref>&subpath=<subpath>
- GET /v1/packages/github/{owner}/{repo}/dependents?subpath=<subpath>
`, stats.TotalPackages, stats.OfficialPackages, stats.PurePackages, stats.FFIPackages, stats.OmittedCapsCount)
}

func (s *Server) handleIndexJSON(w http.ResponseWriter, r *http.Request) {
	entries, err := s.store.ListIndexEntries(r.Context())
	if err != nil {
		s.logger.Error("index.json failed", "err", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load index")
		return
	}
	writeJSON(w, http.StatusOK, "public, max-age=120, stale-while-revalidate=600", map[string]any{
		"generated_at": time.Now().UTC(),
		"schema":       "bloodpkg.index.v1",
		"packages":     entries,
	})
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	stats, err := s.store.GetStats(r.Context())
	if err != nil {
		s.logger.Error("stats failed", "err", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load stats")
		return
	}
	writeJSON(w, http.StatusOK, "public, max-age=60, stale-while-revalidate=300", stats)
}

func (s *Server) handleListMutations(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, err := s.store.ListRecentTagMutations(r.Context(), limit)
	if err != nil {
		s.logger.Error("list mutations failed", "err", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load tag mutations")
		return
	}
	writeJSON(w, http.StatusOK, "public, max-age=120, stale-while-revalidate=600", map[string]any{
		"mutations": items,
	})
}

func (s *Server) handleSearchPackages(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit <= 0 || limit > 100 {
		limit = 24
	}
	params := model.SearchParams{
		Query:    strings.TrimSpace(q.Get("q")),
		Cap:      strings.TrimSpace(q.Get("cap")),
		CapsMode: strings.TrimSpace(q.Get("caps_mode")),
		License:  strings.TrimSpace(q.Get("license")),
		Sort:     strings.TrimSpace(q.Get("sort")),
		Limit:    limit,
		Offset:   db.DecodeCursor(q.Get("cursor")),
	}
	if params.Sort == "" {
		if params.Query != "" {
			params.Sort = "relevance"
		} else {
			params.Sort = "stars"
		}
	}
	if off := q.Get("official"); off != "" {
		b, err := strconv.ParseBool(off)
		if err == nil {
			params.Official = &b
		}
	}
	if ffi := q.Get("ffi"); ffi != "" {
		b, err := strconv.ParseBool(ffi)
		if err == nil {
			params.FFI = &b
		}
	}
	res, err := s.store.SearchPackages(r.Context(), params)
	if err != nil {
		s.logger.Error("search failed", "err", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "search query failed")
		return
	}
	writeJSON(w, http.StatusOK, "public, max-age=30, stale-while-revalidate=120", res)
}

func coordFromRequest(r *chi.Context, req *http.Request) string {
	host := chi.URLParam(req, "host")
	owner := chi.URLParam(req, "owner")
	repo := chi.URLParam(req, "repo")
	subpath := req.URL.Query().Get("subpath")
	_ = r
	return model.CanonicalCoord(host, owner, repo, subpath)
}

func (s *Server) handleGetPackage(w http.ResponseWriter, r *http.Request) {
	coord := coordFromRequest(chi.RouteContext(r.Context()), r)
	detail, err := s.store.GetPackageByCoord(r.Context(), coord)
	if errors.Is(err, db.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "package not indexed")
		return
	}
	if err != nil {
		s.logger.Error("get package failed", "coord", coord, "err", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load package")
		return
	}
	writeJSON(w, http.StatusOK, "public, max-age=60, stale-while-revalidate=300", detail)
}

func (s *Server) handleListVersions(w http.ResponseWriter, r *http.Request) {
	coord := coordFromRequest(chi.RouteContext(r.Context()), r)
	versions, mutations, err := s.store.ListVersions(r.Context(), coord)
	if errors.Is(err, db.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "package not indexed")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load versions")
		return
	}
	writeJSON(w, http.StatusOK, "public, max-age=60, stale-while-revalidate=300", map[string]any{
		"canonical_coord": coord,
		"versions":        versions,
		"tag_mutations":   mutations,
	})
}

func (s *Server) handleDiff(w http.ResponseWriter, r *http.Request) {
	coord := coordFromRequest(chi.RouteContext(r.Context()), r)
	fromRef := strings.TrimSpace(r.URL.Query().Get("from"))
	toRef := strings.TrimSpace(r.URL.Query().Get("to"))
	if fromRef == "" || toRef == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "both 'from' and 'to' query parameters are required")
		return
	}
	fromVer, err := s.store.GetVersionByRef(r.Context(), coord, fromRef)
	if errors.Is(err, db.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "from ref not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load from ref")
		return
	}
	toVer, err := s.store.GetVersionByRef(r.Context(), coord, toRef)
	if errors.Is(err, db.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "to ref not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load to ref")
		return
	}
	diff := trust.ComputeVersionDiff(coord, fromVer, toVer)
	writeJSON(w, http.StatusOK, "public, max-age=120, stale-while-revalidate=600", diff)
}

func (s *Server) handleDependents(w http.ResponseWriter, r *http.Request) {
	coord := coordFromRequest(chi.RouteContext(r.Context()), r)
	deps, err := s.store.ListDependents(r.Context(), coord)
	if errors.Is(err, db.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "package not indexed")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load dependents")
		return
	}
	writeJSON(w, http.StatusOK, "public, max-age=60, stale-while-revalidate=300", map[string]any{
		"canonical_coord": coord,
		"dependents":      deps,
	})
}

func (s *Server) handleCreateSubmission(w http.ResponseWriter, r *http.Request) {
	ip := clientIP(r)
	if !s.limiter.allow(ip) {
		writeError(w, http.StatusTooManyRequests, "rate_limited", "too many requests; please wait a minute")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 16*1024)
	var body struct {
		RepoURL        string `json:"repo_url"`
		Subpath        string `json:"subpath"`
		Note           string `json:"note"`
		Email          string `json:"email"`
		TurnstileToken string `json:"turnstile_token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "bad_json", "invalid JSON payload")
		return
	}
	if !s.verifyTurnstile(r.Context(), body.TurnstileToken, ip) {
		writeError(w, http.StatusBadRequest, "captcha_failed", "bot verification failed")
		return
	}
	email, err := mailer.ValidateEmail(body.Email)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_email", err.Error())
		return
	}
	ref, err := source.ParseGitHubURL(body.RepoURL, body.Subpath)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_url", err.Error())
		return
	}
	note := strings.TrimSpace(body.Note)
	if len(note) > 500 {
		note = note[:500]
	}
	coord := model.CanonicalCoord(ref.Host, ref.Owner, ref.Repo, ref.Subpath)
	normalizedURL := fmt.Sprintf("https://github.com/%s/%s", ref.Owner, ref.Repo)
	sub, err := s.store.CreateSubmission(r.Context(), normalizedURL, coord, ref.Subpath, note, email, s.hashIP(ip))
	if err != nil {
		s.logger.Error("create submission failed", "err", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to queue submission")
		return
	}
	// Submissions await admin approval in /admin/submissions before crawling.
	// Send confirmation with a bounded timeout so email_queued accurately reflects Resend acceptance.
	if email != "" && s.mailer.Enabled() {
		msg := mailer.SubmissionConfirmation{
			To:             email,
			SubmissionID:   sub.ID,
			CanonicalCoord: coord,
			RepoURL:        normalizedURL,
			Subpath:        ref.Subpath,
			PublicBaseURL:  s.cfg.PublicBaseURL,
		}
		emailCtx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		emailID, sendErr := s.mailer.SendSubmissionConfirmation(emailCtx, msg)
		cancel()
		if sendErr != nil {
			s.logger.Warn("submission confirmation email failed", "submission_id", msg.SubmissionID, "err", sendErr)
		} else {
			sub.EmailQueued = true
			s.logger.Info("submission confirmation email sent", "submission_id", msg.SubmissionID, "email_id", emailID)
		}
	}
	if recipients := s.adminNotifyRecipients(); s.mailer.Enabled() && len(recipients) > 0 {
		alert := mailer.AdminSubmissionAlert{
			SubmissionID:   sub.ID,
			CanonicalCoord: coord,
			RepoURL:        normalizedURL,
			Subpath:        ref.Subpath,
			SubmitterEmail: email,
			Note:           note,
			SubmittedAt:    sub.CreatedAt.UTC().Format("2006-01-02 15:04:05 UTC"),
			PublicBaseURL:  s.cfg.PublicBaseURL,
		}
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			id, sendErr := s.mailer.SendAdminSubmissionAlert(ctx, recipients, alert)
			if sendErr != nil {
				s.logger.Warn("admin submission alert email failed", "submission_id", alert.SubmissionID, "err", sendErr)
				return
			}
			s.logger.Info("admin submission alert email sent", "submission_id", alert.SubmissionID, "email_id", id)
		}()
	}
	s.writeHits.Add(1)
	writeJSON(w, http.StatusAccepted, "no-store", sub)
}

func (s *Server) adminNotifyRecipients() []string {
	if len(s.cfg.AdminNotifyEmails) > 0 {
		return append([]string(nil), s.cfg.AdminNotifyEmails...)
	}
	if len(s.cfg.AdminEmails) > 0 {
		return append([]string(nil), s.cfg.AdminEmails...)
	}
	return nil
}

func (s *Server) handleCreateReport(w http.ResponseWriter, r *http.Request) {
	ip := clientIP(r)
	if !s.limiter.allow(ip) {
		writeError(w, http.StatusTooManyRequests, "rate_limited", "too many requests; please wait a minute")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 16*1024)
	var body struct {
		CanonicalCoord string `json:"canonical_coord"`
		VersionRef     string `json:"version_ref"`
		CommitSHA      string `json:"commit_sha"`
		Reason         string `json:"reason"`
		ReporterEmail  string `json:"reporter_email"`
		Details        string `json:"details"`
		TurnstileToken string `json:"turnstile_token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "bad_json", "invalid JSON payload")
		return
	}
	if !s.verifyTurnstile(r.Context(), body.TurnstileToken, ip) {
		writeError(w, http.StatusBadRequest, "captcha_failed", "bot verification failed")
		return
	}
	reporterEmail, err := mailer.ValidateEmail(body.ReporterEmail)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_email", err.Error())
		return
	}
	coord := strings.TrimSpace(body.CanonicalCoord)
	reason := strings.TrimSpace(body.Reason)
	if coord == "" || !validReasons[reason] {
		writeError(w, http.StatusBadRequest, "invalid_report", "canonical_coord and a valid reason are required")
		return
	}
	details := strings.TrimSpace(body.Details)
	if len(details) > 2000 {
		details = details[:2000]
	}
	rep, err := s.store.CreateReport(r.Context(), coord, strings.TrimSpace(body.VersionRef), strings.TrimSpace(body.CommitSHA), reason, details, s.hashIP(ip))
	if errors.Is(err, db.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "target package not found")
		return
	}
	if err != nil {
		s.logger.Error("create report failed", "err", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to record report")
		return
	}
	if recipients := s.adminNotifyRecipients(); s.mailer.Enabled() && len(recipients) > 0 {
		pkgName := ""
		pkgURL := strings.TrimRight(s.cfg.PublicBaseURL, "/") + "/packages"
		if pkgDet, pkgErr := s.store.GetPackageByCoord(r.Context(), coord); pkgErr == nil {
			pkgName = pkgDet.ManifestName
			pkgURL = fmt.Sprintf("%s/p/%s/%s/%s", strings.TrimRight(s.cfg.PublicBaseURL, "/"), pkgDet.SourceHost, pkgDet.Owner, pkgDet.Repo)
			if pkgDet.Subpath != "" {
				pkgURL += "?subpath=" + url.QueryEscape(pkgDet.Subpath)
			}
		}
		alert := mailer.ReportAlert{
			ReportID:       rep.ID,
			PackageName:    pkgName,
			CanonicalCoord: coord,
			PackageURL:     pkgURL,
			VersionRef:     strings.TrimSpace(body.VersionRef),
			CommitSHA:      strings.TrimSpace(body.CommitSHA),
			Reason:         reason,
			ReporterEmail:  reporterEmail,
			Details:        details,
			PublicBaseURL:  s.cfg.PublicBaseURL,
		}
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			id, sendErr := s.mailer.SendReportAlert(ctx, recipients, alert)
			if sendErr != nil {
				s.logger.Warn("report alert email failed", "report_id", alert.ReportID, "err", sendErr)
				return
			}
			s.logger.Info("report alert email sent", "report_id", alert.ReportID, "email_id", id)
		}()
	}
	s.writeHits.Add(1)
	writeJSON(w, http.StatusCreated, "no-store", rep)
}

func (s *Server) verifyTurnstile(ctx context.Context, token, ip string) bool {
	if s.cfg.TurnstileSecret == "" {
		return true
	}
	if strings.TrimSpace(token) == "" {
		return false
	}
	form := url.Values{
		"secret":   {s.cfg.TurnstileSecret},
		"response": {token},
		"remoteip": {ip},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://challenges.cloudflare.com/turnstile/v0/siteverify", strings.NewReader(form.Encode()))
	if err != nil {
		return false
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	var out struct {
		Success bool `json:"success"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return false
	}
	return out.Success
}

func (s *Server) hashIP(ip string) string {
	sum := sha256.Sum256([]byte(s.cfg.IPHashSalt + ":" + ip))
	return hex.EncodeToString(sum[:])
}

func clientIP(r *http.Request) string {
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return host
	}
	return r.RemoteAddr
}

type ipLimiter struct {
	mu      sync.Mutex
	max     int
	window  time.Duration
	buckets map[string][]time.Time
}

func newIPLimiter(max int, window time.Duration) *ipLimiter {
	return &ipLimiter{max: max, window: window, buckets: map[string][]time.Time{}}
}

func (l *ipLimiter) allow(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	cutoff := now.Add(-l.window)
	prev := l.buckets[ip]
	kept := prev[:0]
	for _, t := range prev {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	if len(kept) >= l.max {
		l.buckets[ip] = kept
		return false
	}
	l.buckets[ip] = append(kept, now)
	return true
}
