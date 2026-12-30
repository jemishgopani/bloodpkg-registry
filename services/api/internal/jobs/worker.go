package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/bloodpkg/bloodpkg/services/api/internal/db"
	"github.com/bloodpkg/bloodpkg/services/api/internal/mailer"
	"github.com/bloodpkg/bloodpkg/services/api/internal/model"
	"github.com/bloodpkg/bloodpkg/services/api/internal/parser"
	"github.com/bloodpkg/bloodpkg/services/api/internal/source"
)

type SyncPayload struct {
	Owner           string `json:"owner"`
	Repo            string `json:"repo"`
	Subpath         string `json:"subpath,omitempty"`
	ETag            string `json:"etag,omitempty"`
	DiscoverySource string `json:"discovery_source,omitempty"`
	SubmissionID    string `json:"submission_id,omitempty"`
}

type Runner struct {
	store         db.Store
	provider      source.Provider
	logger        *slog.Logger
	workerID      string
	mailer        mailer.Mailer
	publicBaseURL string
}

func NewRunner(store db.Store, provider source.Provider, logger *slog.Logger, workerID string) *Runner {
	return &Runner{store: store, provider: provider, logger: logger, workerID: workerID}
}

func (r *Runner) WithMailer(m mailer.Mailer, publicBaseURL string) *Runner {
	r.mailer = m
	r.publicBaseURL = strings.TrimRight(strings.TrimSpace(publicBaseURL), "/")
	return r
}

func (r *Runner) Start(ctx context.Context, pollEvery time.Duration) {
	if pollEvery <= 0 {
		pollEvery = 5 * time.Second
	}
	ticker := time.NewTicker(pollEvery)
	defer ticker.Stop()
	r.logger.Info("background worker started", "worker_id", r.workerID, "poll_every", pollEvery.String())
	for {
		select {
		case <-ctx.Done():
			r.logger.Info("background worker stopped")
			return
		case <-ticker.C:
			r.DrainOnce(ctx, 5)
		}
	}
}

func (r *Runner) DrainOnce(ctx context.Context, maxJobs int) {
	for i := 0; i < maxJobs; i++ {
		if ctx.Err() != nil {
			return
		}
		job, err := r.store.ClaimNextJob(ctx, r.workerID)
		if err != nil {
			r.logger.Error("claim job failed", "err", err)
			return
		}
		if job == nil {
			return
		}
		if err := r.handleJob(ctx, job); err != nil {
			retry := time.Duration(job.Attempts*job.Attempts) * time.Minute
			if errors.Is(err, source.ErrRateLimited) {
				retry = 15 * time.Minute
			}
			r.logger.Warn("job failed", "job_id", job.ID, "kind", job.Kind, "err", err, "retry_in", retry.String())
			_ = r.store.FailJob(ctx, job.ID, err.Error(), retry)
			continue
		}
		_ = r.store.CompleteJob(ctx, job.ID)
	}
}

func (r *Runner) handleJob(ctx context.Context, job *db.Job) error {
	switch job.Kind {
	case "sync_repo", "process_submission":
		var p SyncPayload
		if err := json.Unmarshal(job.Payload, &p); err != nil {
			return err
		}
		if p.DiscoverySource == "" {
			p.DiscoverySource = "manual"
		}
		if p.SubmissionID != "" {
			_ = r.store.MarkSubmissionStatus(ctx, p.SubmissionID, "processing", "")
		}
		count, err := r.SyncRepo(ctx, p.Owner, p.Repo, p.Subpath, p.ETag, p.DiscoverySource, 50)
		if p.SubmissionID != "" {
			if err != nil {
				_ = r.store.MarkSubmissionStatus(ctx, p.SubmissionID, "failed", err.Error())
			} else if count == 0 {
				_ = r.store.MarkSubmissionStatus(ctx, p.SubmissionID, "failed", "no package.blood manifest found")
			} else {
				_ = r.store.MarkSubmissionStatus(ctx, p.SubmissionID, "indexed", "")
				r.notifySubmissionIndexed(ctx, p)
			}
		}
		return err
	case "seed_blood":
		_, err := r.SyncRepo(ctx, "anomalyco", "blood", "", "", "official_seed", 150)
		return err
	case "seed_awesome":
		repos, err := r.provider.ListAwesomeBloodRepos(ctx)
		if err != nil {
			return err
		}
		for _, ref := range repos {
			if ref.Owner == "anomalyco" && ref.Repo == "blood" {
				continue
			}
			_ = r.store.EnqueueJob(ctx, "sync_repo", SyncPayload{
				Owner:           ref.Owner,
				Repo:            ref.Repo,
				DiscoverySource: "awesome_blood",
			}, fmt.Sprintf("sync:%s/%s", ref.Owner, ref.Repo), time.Now().UTC())
		}
		return nil
	default:
		return fmt.Errorf("unknown job kind %q", job.Kind)
	}
}

// SyncRepo indexes all package.blood manifests found in a GitHub repository (or a single subpath).
func (r *Runner) SyncRepo(ctx context.Context, owner, repo, onlySubpath, etag, discoverySource string, maxManifests int) (int, error) {
	owner = strings.ToLower(strings.TrimSpace(owner))
	repo = strings.ToLower(strings.TrimSpace(repo))
	meta, err := r.provider.FetchRepo(ctx, owner, repo, etag)
	if errors.Is(err, source.ErrNotModified) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	if meta.DefaultBranch == "" {
		meta.DefaultBranch = "main"
	}

	// Prefer latest Git tag; fall back to default branch HEAD for pre-release repos.
	tags, _ := r.provider.FetchTags(ctx, owner, repo, 5)
	gitRef := meta.DefaultBranch
	commitSHA := ""
	versionLabel := meta.DefaultBranch
	if len(tags) > 0 {
		gitRef = tags[0].Name
		commitSHA = tags[0].CommitSHA
		versionLabel = tags[0].Name
	} else {
		headSHA, err := r.provider.ResolveBranchHead(ctx, owner, repo, meta.DefaultBranch)
		if err != nil {
			return 0, fmt.Errorf("resolve HEAD for %s/%s: %w", owner, repo, err)
		}
		commitSHA = headSHA
	}

	var manifestPaths []string
	onlySubpath = strings.Trim(onlySubpath, "/")
	if onlySubpath != "" {
		manifestPaths = []string{path.Join(onlySubpath, "package.blood")}
	} else {
		paths, err := r.provider.DiscoverManifestPaths(ctx, owner, repo, commitSHA)
		if err != nil {
			return 0, fmt.Errorf("discover manifests for %s/%s: %w", owner, repo, err)
		}
		// Keep official root + pkg/* prioritized and skip test fixtures/examples clutter.
		for _, p := range paths {
			if strings.Contains(p, "/testdata/") || strings.Contains(p, "/fixtures/") || strings.Contains(p, "/refusals/") {
				continue
			}
			if owner == "anomalyco" && repo == "blood" && p != "package.blood" && !strings.HasPrefix(p, "pkg/") {
				continue
			}
			manifestPaths = append(manifestPaths, p)
		}
	}

	if maxManifests > 0 && len(manifestPaths) > maxManifests {
		manifestPaths = manifestPaths[:maxManifests]
	}

	indexed := 0
	isOfficial := owner == "anomalyco" && repo == "blood"
	for _, mp := range manifestPaths {
		raw, err := r.provider.FetchFile(ctx, owner, repo, commitSHA, mp)
		if err != nil {
			r.logger.Warn("fetch manifest failed", "repo", owner+"/"+repo, "path", mp, "err", err)
			continue
		}
		subpath := ""
		if mp != "package.blood" {
			subpath = strings.TrimSuffix(mp, "/package.blood")
		}
		pp := parser.ParsePackage(raw)
		name := pp.Name
		if name == "" {
			if subpath != "" {
				name = path.Base(subpath)
			} else {
				name = repo
			}
		}
		desc := pp.Description
		if desc == "" {
			desc = meta.Description
		}
		readme := ""
		readmePath := "README.md"
		if subpath != "" {
			readmePath = path.Join(subpath, "README.md")
		}
		if rm, err := r.provider.FetchFile(ctx, owner, repo, commitSHA, readmePath); err == nil {
			if len(rm) > 128*1024 {
				rm = rm[:128*1024]
			}
			readme = rm
		} else {
			readmePath = ""
		}

		allDeps := make([]model.Dependency, 0, len(pp.Deps)+len(pp.TestDeps))
		for _, d := range pp.Deps {
			if d.SourceKind == "workspace" && isOfficial {
				d.DepCoord = model.CanonicalCoord("github", owner, repo, path.Join("pkg", strings.ReplaceAll(d.DepName, ".", "/")))
			}
			allDeps = append(allDeps, d)
		}
		allDeps = append(allDeps, pp.TestDeps...)

		vLabel := versionLabel
		if pp.Version != "" {
			vLabel = pp.Version
		}
		ver := model.VersionRecord{
			VersionLabel:          vLabel,
			GitRef:                gitRef,
			ResolvedCommitSHA:     commitSHA,
			PublishedAt:           meta.PushedAt,
			EntryPoint:            pp.Entry,
			SrcDir:                pp.Src,
			ManifestSchemaVersion: pp.SchemaVersion,
			ParseStatus:           pp.Status,
			ParseError:            pp.Error,
			DocWarnings:           pp.DocWarnings,
			UnloadedGlobs:         pp.Unloaded,
			RawManifest:           raw,
			ManifestSHA256:        pp.SHA256,
			CapsMode:              pp.CapsMode,
			RuntimeCaps:           pp.Caps,
			TestCaps:              pp.TestCaps,
			HasFFI:                pp.FFI.Enabled,
			FFISummary:            pp.FFI,
			Dependencies:          allDeps,
			Grants:                pp.Grants,
		}
		snap := model.PackageSnapshot{
			CanonicalCoord:  model.CanonicalCoord("github", owner, repo, subpath),
			SourceHost:      "github",
			Owner:           owner,
			Repo:            repo,
			Subpath:         subpath,
			ManifestName:    name,
			Description:     desc,
			RepoURL:         meta.HTMLURL,
			HomepageURL:     meta.HomepageURL,
			LicenseSPDX:     firstNonEmpty(pp.License, meta.LicenseSPDX),
			DefaultBranch:   meta.DefaultBranch,
			Topics:          meta.Topics,
			Stars:           meta.Stars,
			Forks:           meta.Forks,
			OpenIssues:      meta.OpenIssues,
			RepoCreatedAt:   meta.CreatedAt,
			LastCommitAt:    meta.PushedAt,
			IsArchived:      meta.Archived,
			IsOfficial:      isOfficial,
			DiscoverySource: discoverySource,
			ReadmeMarkdown:  readme,
			ReadmePath:      readmePath,
			Version:         ver,
			ETag:            meta.ETag,
			HTTPStatus:      meta.HTTPStatus,
		}
		mutated, err := r.store.UpsertPackageSnapshot(ctx, snap)
		if err != nil {
			r.logger.Error("upsert snapshot failed", "coord", snap.CanonicalCoord, "err", err)
			continue
		}
		if mutated {
			r.logger.Warn("TAG MUTATION DETECTED", "coord", snap.CanonicalCoord, "ref", gitRef, "new_sha", commitSHA)
		}
		indexed++
	}
	return indexed, nil
}

func (r *Runner) notifySubmissionIndexed(ctx context.Context, p SyncPayload) {
	if r.mailer == nil || !r.mailer.Enabled() || p.SubmissionID == "" {
		return
	}
	adminStore, ok := r.store.(db.AdminStore)
	if !ok {
		return
	}
	sub, err := adminStore.GetAdminSubmission(ctx, p.SubmissionID)
	if err != nil || strings.TrimSpace(sub.SubmitterEmail) == "" {
		return
	}
	base := r.publicBaseURL
	if base == "" {
		base = "https://bloodpkg.com"
	}
	pkgURL := fmt.Sprintf("%s/p/github/%s/%s", base, url.PathEscape(strings.ToLower(p.Owner)), url.PathEscape(strings.ToLower(p.Repo)))
	if sp := strings.Trim(p.Subpath, "/"); sp != "" {
		pkgURL += "?subpath=" + url.QueryEscape(sp)
	}
	emailCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	id, sendErr := r.mailer.SendSubmissionDecision(emailCtx, mailer.SubmissionDecision{
		To:             sub.SubmitterEmail,
		SubmissionID:   sub.ID,
		CanonicalCoord: sub.CanonicalCoord,
		RepoURL:        sub.RepoURL,
		Subpath:        sub.Subpath,
		Decision:       "indexed",
		PackageURL:     pkgURL,
		Note:           sub.InternalNote,
		PublicBaseURL:  base,
	})
	if sendErr != nil {
		r.logger.Warn("submission indexed email failed", "submission_id", sub.ID, "err", sendErr)
		return
	}
	r.logger.Info("submission indexed email sent", "submission_id", sub.ID, "email_id", id)
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
