package httpapi

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/bloodpkg/bloodpkg/services/api/internal/db"
	"github.com/bloodpkg/bloodpkg/services/api/internal/jobs"
	"github.com/bloodpkg/bloodpkg/services/api/internal/mailer"
	"github.com/bloodpkg/bloodpkg/services/api/internal/model"
	"github.com/bloodpkg/bloodpkg/services/api/internal/source"
	"github.com/go-chi/chi/v5"
)

type adminCtxKey struct{}

func (s *Server) mountAdminRoutes(r chi.Router) {
	r.Route("/admin", func(r chi.Router) {
		// Unauthenticated OTP auth endpoints (strictly rate-limited).
		r.Post("/auth/request", s.handleAdminAuthRequest)
		r.Post("/auth/verify", s.handleAdminAuthVerify)

		// All remaining /v1/admin/* routes require a valid allowlisted session token.
		r.Group(func(r chi.Router) {
			r.Use(s.requireAdmin)
			r.Get("/me", s.handleAdminMe)
			r.Post("/auth/logout", s.handleAdminLogout)
			r.Get("/dashboard", s.handleAdminDashboard)
			r.Get("/submissions", s.handleAdminListSubmissions)
			r.Post("/submissions/{id}/approve", s.handleAdminApproveSubmission)
			r.Post("/submissions/{id}/reject", s.handleAdminRejectSubmission)
			r.Get("/packages", s.handleAdminListPackages)
			r.Get("/packages/{id}", s.handleAdminGetPackage)
			r.Post("/packages/{id}/visibility", s.handleAdminSetVisibility)
			r.Post("/packages/{id}/reindex", s.handleAdminReindexPackage)
			r.Get("/reports", s.handleAdminListReports)
			r.Post("/reports/{id}/resolve", s.handleAdminResolveReport)
			r.Post("/reports/{id}/dismiss", s.handleAdminDismissReport)
			r.Get("/health", s.handleAdminSyncHealth)
		})
	})
}

func (s *Server) isAdminEmail(email string) bool {
	return slices.Contains(s.cfg.AdminEmails, strings.ToLower(strings.TrimSpace(email)))
}

func (s *Server) hashAdminSecret(val string) string {
	mac := hmac.New(sha256.New, []byte(s.cfg.AdminSessionSecret))
	mac.Write([]byte(val))
	return hex.EncodeToString(mac.Sum(nil))
}

func generateOTPCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

func generateSessionToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func extractBearer(r *http.Request) string {
	auth := strings.TrimSpace(r.Header.Get("Authorization"))
	if len(auth) > 7 && strings.EqualFold(auth[:7], "Bearer ") {
		return strings.TrimSpace(auth[7:])
	}
	return ""
}

func (s *Server) requireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.admin == nil {
			writeError(w, http.StatusServiceUnavailable, "admin_disabled", "admin panel is not configured")
			return
		}
		tok := extractBearer(r)
		if tok == "" {
			writeError(w, http.StatusUnauthorized, "unauthorized", "authentication required")
			return
		}
		sess, err := s.admin.GetAdminSessionByTokenHash(r.Context(), s.hashAdminSecret(tok))
		if err != nil || !s.isAdminEmail(sess.Email) {
			writeError(w, http.StatusUnauthorized, "unauthorized", "invalid or expired session")
			return
		}
		_ = s.admin.TouchAdminSession(r.Context(), sess.ID)
		ctx := context.WithValue(r.Context(), adminCtxKey{}, sess)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func adminSessionFromCtx(ctx context.Context) model.AdminSession {
	sess, _ := ctx.Value(adminCtxKey{}).(model.AdminSession)
	return sess
}

func (s *Server) handleAdminAuthRequest(w http.ResponseWriter, r *http.Request) {
	if s.admin == nil || len(s.cfg.AdminEmails) == 0 {
		writeError(w, http.StatusServiceUnavailable, "admin_disabled", "admin access is not configured")
		return
	}
	ip := clientIP(r)
	if !s.authLimiter.allow(ip) {
		writeError(w, http.StatusTooManyRequests, "rate_limited", "too many sign-in attempts; wait a minute")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4*1024)
	var body struct {
		Email string `json:"email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "bad_json", "invalid JSON payload")
		return
	}
	email, err := mailer.ValidateEmail(body.Email)
	if err != nil || email == "" {
		writeError(w, http.StatusBadRequest, "invalid_email", "valid email address is required")
		return
	}

	// Generic response prevents enumerating allowlisted admin emails.
	generic := map[string]string{
		"status":  "ok",
		"message": "If this email is allowlisted, a 6-digit sign-in code has been sent.",
	}
	if !s.isAdminEmail(email) {
		writeJSON(w, http.StatusAccepted, "no-store", generic)
		return
	}

	code, err := generateOTPCode()
	if err != nil {
		s.logger.Error("otp generation failed", "err", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to generate login code")
		return
	}
	expiresAt := time.Now().UTC().Add(10 * time.Minute)
	if err := s.admin.CreateAdminLoginCode(r.Context(), email, s.hashAdminSecret(email+":"+code), expiresAt); err != nil {
		s.logger.Error("store login code failed", "err", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to store login code")
		return
	}

	if !s.mailer.Enabled() {
		s.logger.Warn("admin login code generated but mailer is disabled", "email", email)
		writeJSON(w, http.StatusAccepted, "no-store", generic)
		return
	}

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		id, sendErr := s.mailer.SendAdminLoginCode(ctx, email, code, s.cfg.PublicBaseURL)
		if sendErr != nil {
			s.logger.Warn("admin login email failed", "email", email, "err", sendErr)
			return
		}
		s.logger.Info("admin login email sent", "email", email, "email_id", id)
	}()

	writeJSON(w, http.StatusAccepted, "no-store", generic)
}

func (s *Server) handleAdminAuthVerify(w http.ResponseWriter, r *http.Request) {
	if s.admin == nil || len(s.cfg.AdminEmails) == 0 {
		writeError(w, http.StatusServiceUnavailable, "admin_disabled", "admin access is not configured")
		return
	}
	ip := clientIP(r)
	if !s.authLimiter.allow(ip) {
		writeError(w, http.StatusTooManyRequests, "rate_limited", "too many verification attempts; wait a minute")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 4*1024)
	var body struct {
		Email string `json:"email"`
		Code  string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "bad_json", "invalid JSON payload")
		return
	}
	email, err := mailer.ValidateEmail(body.Email)
	code := strings.TrimSpace(body.Code)
	if err != nil || email == "" || len(code) != 6 {
		writeError(w, http.StatusUnauthorized, "invalid_code", "invalid email or sign-in code")
		return
	}
	if !s.isAdminEmail(email) {
		writeError(w, http.StatusUnauthorized, "invalid_code", "invalid email or sign-in code")
		return
	}

	id, storedHash, attempts, expiresAt, err := s.admin.GetLatestActiveLoginCode(r.Context(), email)
	if err != nil || attempts >= 5 || time.Now().UTC().After(expiresAt) {
		writeError(w, http.StatusUnauthorized, "invalid_code", "sign-in code expired or invalid")
		return
	}

	wantHash := s.hashAdminSecret(email + ":" + code)
	if subtle.ConstantTimeCompare([]byte(wantHash), []byte(storedHash)) != 1 {
		_ = s.admin.IncrementLoginCodeAttempts(r.Context(), id)
		writeError(w, http.StatusUnauthorized, "invalid_code", "invalid email or sign-in code")
		return
	}

	if err := s.admin.MarkLoginCodeUsed(r.Context(), id); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to finalize login")
		return
	}

	tok, err := generateSessionToken()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to create session")
		return
	}
	sessExpires := time.Now().UTC().Add(7 * 24 * time.Hour)
	sess, err := s.admin.CreateAdminSession(r.Context(), email, s.hashAdminSecret(tok), s.hashIP(ip), sessExpires)
	if err != nil {
		s.logger.Error("create session failed", "err", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to create session")
		return
	}
	_ = s.admin.RecordAuditLog(r.Context(), email, "admin.login", "session", sess.ID, map[string]string{})
	writeJSON(w, http.StatusOK, "no-store", map[string]any{
		"token":      tok,
		"email":      sess.Email,
		"expires_at": sess.ExpiresAt,
	})
}

func (s *Server) handleAdminMe(w http.ResponseWriter, r *http.Request) {
	sess := adminSessionFromCtx(r.Context())
	writeJSON(w, http.StatusOK, "no-store", map[string]any{
		"email":      sess.Email,
		"expires_at": sess.ExpiresAt,
	})
}

func (s *Server) handleAdminLogout(w http.ResponseWriter, r *http.Request) {
	tok := extractBearer(r)
	if tok != "" {
		_ = s.admin.DeleteAdminSessionByTokenHash(r.Context(), s.hashAdminSecret(tok))
	}
	sess := adminSessionFromCtx(r.Context())
	_ = s.admin.RecordAuditLog(r.Context(), sess.Email, "admin.logout", "session", sess.ID, map[string]string{})
	writeJSON(w, http.StatusOK, "no-store", map[string]string{"status": "ok"})
}

func (s *Server) handleAdminDashboard(w http.ResponseWriter, r *http.Request) {
	dash, err := s.admin.GetAdminDashboard(r.Context())
	if err != nil {
		s.logger.Error("admin dashboard failed", "err", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load dashboard")
		return
	}
	writeJSON(w, http.StatusOK, "no-store", dash)
}

func (s *Server) handleAdminListSubmissions(w http.ResponseWriter, r *http.Request) {
	status := strings.TrimSpace(r.URL.Query().Get("status"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, err := s.admin.ListAdminSubmissions(r.Context(), status, limit)
	if err != nil {
		s.logger.Error("admin list submissions failed", "err", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load submissions")
		return
	}
	writeJSON(w, http.StatusOK, "no-store", map[string]any{"items": items})
}

func (s *Server) handleAdminApproveSubmission(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	sess := adminSessionFromCtx(r.Context())
	r.Body = http.MaxBytesReader(w, r.Body, 8*1024)
	var body struct {
		InternalNote string `json:"internal_note"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	note := strings.TrimSpace(body.InternalNote)
	if len(note) > 1000 {
		note = note[:1000]
	}

	sub, err := s.admin.GetAdminSubmission(r.Context(), id)
	if errors.Is(err, db.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "submission not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load submission")
		return
	}
	ref, err := source.ParseGitHubURL(sub.RepoURL, sub.Subpath)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_url", err.Error())
		return
	}
	if err := s.admin.UpdateSubmissionReview(r.Context(), id, "processing", note, sess.Email, false); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to update submission")
		return
	}
	if err := s.store.EnqueueJob(r.Context(), "process_submission", jobs.SyncPayload{
		Owner:           ref.Owner,
		Repo:            ref.Repo,
		Subpath:         ref.Subpath,
		DiscoverySource: "submission",
		SubmissionID:    sub.ID,
	}, "submit:"+sub.CanonicalCoord, time.Now().UTC()); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to enqueue crawl job")
		return
	}
	_ = s.admin.RecordAuditLog(r.Context(), sess.Email, "submission.approve", "submission", sub.ID, map[string]string{
		"coord": sub.CanonicalCoord,
		"note":  note,
	})
	writeJSON(w, http.StatusOK, "no-store", map[string]string{"status": "processing", "id": sub.ID})
}

func (s *Server) handleAdminRejectSubmission(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	sess := adminSessionFromCtx(r.Context())
	r.Body = http.MaxBytesReader(w, r.Body, 8*1024)
	var body struct {
		InternalNote string `json:"internal_note"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	note := strings.TrimSpace(body.InternalNote)
	if len(note) > 1000 {
		note = note[:1000]
	}

	sub, err := s.admin.GetAdminSubmission(r.Context(), id)
	if errors.Is(err, db.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "submission not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load submission")
		return
	}
	if err := s.admin.UpdateSubmissionReview(r.Context(), id, "rejected", note, sess.Email, true); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to update submission")
		return
	}
	_ = s.admin.RecordAuditLog(r.Context(), sess.Email, "submission.reject", "submission", sub.ID, map[string]string{
		"coord": sub.CanonicalCoord,
		"note":  note,
	})
	emailSent := false
	if strings.TrimSpace(sub.SubmitterEmail) != "" && s.mailer.Enabled() {
		emailCtx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		emailID, sendErr := s.mailer.SendSubmissionDecision(emailCtx, mailer.SubmissionDecision{
			To:             sub.SubmitterEmail,
			SubmissionID:   sub.ID,
			CanonicalCoord: sub.CanonicalCoord,
			RepoURL:        sub.RepoURL,
			Subpath:        sub.Subpath,
			Decision:       "rejected",
			Note:           note,
			PublicBaseURL:  s.cfg.PublicBaseURL,
		})
		cancel()
		if sendErr != nil {
			s.logger.Warn("submission rejection email failed", "submission_id", sub.ID, "err", sendErr)
		} else {
			emailSent = true
			s.logger.Info("submission rejection email sent", "submission_id", sub.ID, "email_id", emailID)
		}
	}
	writeJSON(w, http.StatusOK, "no-store", map[string]any{"status": "rejected", "id": sub.ID, "email_sent": emailSent})
}

func (s *Server) handleAdminListPackages(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))
	list, err := s.admin.ListAdminPackages(r.Context(), q.Get("q"), q.Get("visibility"), q.Get("origin"), limit, offset)
	if err != nil {
		s.logger.Error("admin list packages failed", "err", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to list packages")
		return
	}
	writeJSON(w, http.StatusOK, "no-store", list)
}

func (s *Server) handleAdminGetPackage(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	d, err := s.admin.GetAdminPackageDetail(r.Context(), id)
	if errors.Is(err, db.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "package not found")
		return
	}
	if err != nil {
		s.logger.Error("admin get package failed", "id", id, "err", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load package")
		return
	}
	writeJSON(w, http.StatusOK, "no-store", d)
}

func (s *Server) handleAdminSetVisibility(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	sess := adminSessionFromCtx(r.Context())
	r.Body = http.MaxBytesReader(w, r.Body, 4*1024)
	var body struct {
		IsHidden bool `json:"is_hidden"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "bad_json", "invalid JSON payload")
		return
	}
	pkg, err := s.admin.SetPackageVisibility(r.Context(), id, body.IsHidden)
	if errors.Is(err, db.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "package not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to update visibility")
		return
	}
	action := "package.unhide"
	if body.IsHidden {
		action = "package.hide"
	}
	_ = s.admin.RecordAuditLog(r.Context(), sess.Email, action, "package", pkg.ID, map[string]string{
		"coord": pkg.CanonicalCoord,
	})
	writeJSON(w, http.StatusOK, "no-store", pkg)
}

func (s *Server) handleAdminReindexPackage(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	sess := adminSessionFromCtx(r.Context())
	pkg, err := s.admin.GetAdminPackageDetail(r.Context(), id)
	if errors.Is(err, db.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "package not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load package")
		return
	}
	_ = s.admin.ResetPackageNextSync(r.Context(), pkg.ID)
	if err := s.store.EnqueueJob(r.Context(), "sync_repo", jobs.SyncPayload{
		Owner:           pkg.Owner,
		Repo:            pkg.Repo,
		Subpath:         pkg.Subpath,
		DiscoverySource: pkg.DiscoverySource,
	}, "reindex:"+pkg.CanonicalCoord, time.Now().UTC()); err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to enqueue re-index job")
		return
	}
	_ = s.admin.RecordAuditLog(r.Context(), sess.Email, "package.reindex", "package", pkg.ID, map[string]string{
		"coord": pkg.CanonicalCoord,
	})
	writeJSON(w, http.StatusAccepted, "no-store", map[string]string{"status": "queued", "id": pkg.ID})
}

func (s *Server) handleAdminListReports(w http.ResponseWriter, r *http.Request) {
	status := strings.TrimSpace(r.URL.Query().Get("status"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, err := s.admin.ListAdminReports(r.Context(), status, limit)
	if err != nil {
		s.logger.Error("admin list reports failed", "err", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load reports")
		return
	}
	writeJSON(w, http.StatusOK, "no-store", map[string]any{"items": items})
}

func (s *Server) handleAdminResolveReport(w http.ResponseWriter, r *http.Request) {
	s.updateAdminReport(w, r, "resolved", "report.resolve")
}

func (s *Server) handleAdminDismissReport(w http.ResponseWriter, r *http.Request) {
	s.updateAdminReport(w, r, "dismissed", "report.dismiss")
}

func (s *Server) updateAdminReport(w http.ResponseWriter, r *http.Request, targetStatus, auditAction string) {
	id := chi.URLParam(r, "id")
	sess := adminSessionFromCtx(r.Context())
	r.Body = http.MaxBytesReader(w, r.Body, 8*1024)
	var body struct {
		ModeratorNote string `json:"moderator_note"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	note := strings.TrimSpace(body.ModeratorNote)
	if len(note) > 1000 {
		note = note[:1000]
	}

	rep, err := s.admin.GetAdminReport(r.Context(), id)
	if errors.Is(err, db.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "report not found")
		return
	}
	if err != nil {
		s.logger.Error("admin get report failed", "id", id, "err", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load report")
		return
	}
	if err := s.admin.UpdateReportStatus(r.Context(), id, targetStatus, note); err != nil {
		if errors.Is(err, db.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not_found", "report not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to update report")
		return
	}
	_ = s.admin.RecordAuditLog(r.Context(), sess.Email, auditAction, "report", rep.ID, map[string]string{
		"coord":  rep.CanonicalCoord,
		"reason": rep.Reason,
		"note":   note,
	})
	writeJSON(w, http.StatusOK, "no-store", map[string]string{"status": targetStatus, "id": rep.ID})
}

func (s *Server) handleAdminSyncHealth(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	health, err := s.admin.GetAdminSyncHealth(r.Context(), limit)
	if err != nil {
		s.logger.Error("admin sync health failed", "err", err)
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load sync health")
		return
	}
	writeJSON(w, http.StatusOK, "no-store", health)
}
