package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/bloodpkg/bloodpkg/services/api/internal/config"
	"github.com/bloodpkg/bloodpkg/services/api/internal/db"
	"github.com/bloodpkg/bloodpkg/services/api/internal/mailer"
	"github.com/bloodpkg/bloodpkg/services/api/internal/model"
)

type fakeStore struct {
	pkgs     map[string]model.PackageDetail
	versions map[string]map[string]model.VersionRecord
	jobs     int
	reports  int
}

func newFakeStore() *fakeStore {
	sha1 := "1111111111111111111111111111111111111111"
	sha2 := "2222222222222222222222222222222222222222"
	v1 := model.VersionRecord{GitRef: "v0.1.0", ResolvedCommitSHA: sha1, CapsMode: model.CapsEmpty, RuntimeCaps: []string{}, TestCaps: []string{}}
	v2 := model.VersionRecord{GitRef: "v0.2.0", ResolvedCommitSHA: sha2, CapsMode: model.CapsExplicitList, RuntimeCaps: []string{"Net"}, TestCaps: []string{}}
	coord := "github:anomalyco/blood//pkg/ui"
	return &fakeStore{
		pkgs: map[string]model.PackageDetail{
			coord: {
				PackageSummary: model.PackageSummary{
					ID:             "pkg-1",
					CanonicalCoord: coord,
					SourceHost:     "github",
					Owner:          "anomalyco",
					Repo:           "blood",
					Subpath:        "pkg/ui",
					ManifestName:   "ui",
					LatestRef:      "v0.2.0",
					LatestSHA:      sha2,
					LatestCapsMode: model.CapsEmpty,
					LatestHasFFI:   true,
					IsOfficial:     true,
				},
			},
		},
		versions: map[string]map[string]model.VersionRecord{
			coord: {"v0.1.0": v1, "v0.2.0": v2},
		},
	}
}

func (f *fakeStore) Ping(context.Context) error { return nil }
func (f *fakeStore) SearchPackages(context.Context, model.SearchParams) (model.SearchResult, error) {
	items := make([]model.PackageSummary, 0, len(f.pkgs))
	for _, p := range f.pkgs {
		items = append(items, p.PackageSummary)
	}
	return model.SearchResult{Items: items, Total: len(items)}, nil
}
func (f *fakeStore) GetPackageByCoord(_ context.Context, c string) (model.PackageDetail, error) {
	p, ok := f.pkgs[c]
	if !ok {
		return model.PackageDetail{}, db.ErrNotFound
	}
	return p, nil
}
func (f *fakeStore) ListVersions(_ context.Context, c string) ([]model.VersionRecord, []model.TagMutation, error) {
	vm, ok := f.versions[c]
	if !ok {
		return nil, nil, db.ErrNotFound
	}
	out := make([]model.VersionRecord, 0, len(vm))
	for _, v := range vm {
		out = append(out, v)
	}
	return out, []model.TagMutation{}, nil
}
func (f *fakeStore) GetVersionByRef(_ context.Context, c, ref string) (model.VersionRecord, error) {
	vm, ok := f.versions[c]
	if !ok {
		return model.VersionRecord{}, db.ErrNotFound
	}
	v, ok := vm[ref]
	if !ok {
		return model.VersionRecord{}, db.ErrNotFound
	}
	return v, nil
}
func (f *fakeStore) ListDependents(_ context.Context, c string) ([]model.DependentSummary, error) {
	if _, ok := f.pkgs[c]; !ok {
		return nil, db.ErrNotFound
	}
	return []model.DependentSummary{}, nil
}
func (f *fakeStore) GetStats(context.Context) (model.Stats, error) {
	return model.Stats{TotalPackages: len(f.pkgs), OfficialPackages: 1, FFIPackages: 1}, nil
}
func (f *fakeStore) ListIndexEntries(context.Context) ([]model.IndexEntry, error) {
	return []model.IndexEntry{}, nil
}
func (f *fakeStore) ListRecentTagMutations(context.Context, int) ([]model.TagMutationFeedItem, error) {
	return []model.TagMutationFeedItem{
		{
			ID:             "mut-1",
			CanonicalCoord: "github:anomalyco/blood//pkg/ui",
			SourceHost:     "github",
			Owner:          "anomalyco",
			Repo:           "blood",
			Subpath:        "pkg/ui",
			ManifestName:   "ui",
			GitRef:         "v0.2.0",
			PreviousSHA:    "1111111111111111111111111111111111111111",
			NewSHA:         "2222222222222222222222222222222222222222",
			DetectedAt:     time.Now().UTC(),
		},
	}, nil
}
func (f *fakeStore) CreateSubmission(_ context.Context, u, c, sub, note, email, _ string) (model.Submission, error) {
	return model.Submission{ID: "sub-1", RepoURL: u, CanonicalCoord: c, Subpath: sub, Note: note, SubmitterEmail: email, Status: "queued"}, nil
}
func (f *fakeStore) CreateReport(_ context.Context, c, vr, sha, reason, details, _ string) (model.Report, error) {
	if _, ok := f.pkgs[c]; !ok {
		return model.Report{}, db.ErrNotFound
	}
	f.reports++
	return model.Report{ID: "rep-1", CanonicalCoord: c, VersionRef: vr, CommitSHA: sha, Reason: reason, Details: details, Status: "open"}, nil
}
func (f *fakeStore) UpsertPackageSnapshot(context.Context, model.PackageSnapshot) (bool, error) {
	return false, nil
}
func (f *fakeStore) ListDueSyncCoords(context.Context, int) ([]db.SyncTarget, error) { return nil, nil }
func (f *fakeStore) ListDueSyncTargets(context.Context, int, bool) ([]db.SyncTarget, error) {
	return nil, nil
}
func (f *fakeStore) GetSyncTargetByCoord(context.Context, string) (db.SyncTarget, error) {
	return db.SyncTarget{}, db.ErrNotFound
}
func (f *fakeStore) RecordSyncOutcome(context.Context, db.SyncOutcome) error { return nil }
func (f *fakeStore) MarkSubmissionStatus(context.Context, string, string, string) error {
	return nil
}
func (f *fakeStore) ReparseAll(context.Context, time.Time) (int, error) { return 0, nil }
func (f *fakeStore) EnqueueJob(context.Context, string, any, string, time.Time) error {
	f.jobs++
	return nil
}
func (f *fakeStore) ClaimNextJob(context.Context, string) (*db.Job, error) { return nil, nil }
func (f *fakeStore) CompleteJob(context.Context, int64) error               { return nil }
func (f *fakeStore) FailJob(context.Context, int64, string, time.Duration) error {
	return nil
}

type fakeMailer struct {
	sent chan mailer.SubmissionConfirmation
	err  error
}

func (m *fakeMailer) Enabled() bool { return true }
func (m *fakeMailer) SendSubmissionConfirmation(_ context.Context, msg mailer.SubmissionConfirmation) (string, error) {
	if m.err != nil {
		return "", m.err
	}
	m.sent <- msg
	return "email-123", nil
}
func (m *fakeMailer) SendAdminLoginCode(context.Context, string, string, string) (string, error) {
	return "otp-123", nil
}
func (m *fakeMailer) SendReportAlert(context.Context, []string, mailer.ReportAlert) (string, error) {
	return "rep-123", nil
}
func (m *fakeMailer) SendSubmissionDecision(context.Context, mailer.SubmissionDecision) (string, error) {
	return "dec-123", nil
}
func (m *fakeMailer) SendAdminSubmissionAlert(context.Context, []string, mailer.AdminSubmissionAlert) (string, error) {
	return "sub-alert-123", nil
}

func testHandler() (http.Handler, *fakeStore) {
	h, fs, _ := testHandlerWithMailer()
	return h, fs
}

func testHandlerWithMailer() (http.Handler, *fakeStore, *fakeMailer) {
	fs := newFakeStore()
	fm := &fakeMailer{sent: make(chan mailer.SubmissionConfirmation, 2)}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	cfg := config.Config{AllowedOrigins: []string{"http://localhost:3000"}, PublicBaseURL: "https://bloodpkg.com", IPHashSalt: "salt"}
	return New(fs, cfg, logger, fm), fs, fm
}

func TestAPIHealthSearchDetailDiffAndLLMsTxt(t *testing.T) {
	h, fs := testHandler()

	// Health
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusOK || rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("health unexpected: %d headers=%v", rec.Code, rec.Header())
	}

	// LLMs.txt
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/llms.txt", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "caps_mode") {
		t.Fatalf("llms.txt unexpected: %d %s", rec.Code, rec.Body.String())
	}

	// Detail with subpath
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/packages/github/anomalyco/blood?subpath=pkg/ui", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("detail code=%d body=%s", rec.Code, rec.Body.String())
	}

	// Diff detects escalation
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/packages/github/anomalyco/blood/diff?subpath=pkg/ui&from=v0.1.0&to=v0.2.0", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("diff code=%d body=%s", rec.Code, rec.Body.String())
	}
	var diff model.VersionDiff
	if err := json.Unmarshal(rec.Body.Bytes(), &diff); err != nil || !diff.Escalated {
		t.Fatalf("expected Escalated=true, got %+v err=%v", diff, err)
	}

	// Submission rejects non-GitHub URL
	bad := bytes.NewBufferString(`{"repo_url":"https://evil.example/a/b"}`)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/submissions", bad))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for non-github url, got %d", rec.Code)
	}

	// Submission accepts valid GitHub URL & stays queued for admin approval
	good := bytes.NewBufferString(`{"repo_url":"https://github.com/acme/demo","subpath":"pkg/foo"}`)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/submissions", good))
	if rec.Code != http.StatusAccepted || fs.jobs != 0 {
		t.Fatalf("expected 202 and 0 jobs (awaiting admin approval), got %d jobs=%d body=%s", rec.Code, fs.jobs, rec.Body.String())
	}

	// Report succeeds for indexed package
	rep := bytes.NewBufferString(`{"canonical_coord":"github:anomalyco/blood//pkg/ui","reason":"tag_tampering","details":"check sha"}`)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/reports", rep))
	if rec.Code != http.StatusCreated || fs.reports != 1 {
		t.Fatalf("expected 201 and 1 report, got %d body=%s", rec.Code, rec.Body.String())
	}

	// Public mutations feed returns moved tags
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/mutations?limit=10", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "mut-1") {
		t.Fatalf("expected 200 and mut-1 from /v1/mutations, got %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestSubmissionConfirmationEmail(t *testing.T) {
	h, fs, fm := testHandlerWithMailer()

	// Invalid email rejected
	bad := bytes.NewBufferString(`{"repo_url":"https://github.com/acme/demo","email":"not-an-email"}`)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/submissions", bad))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid email, got %d body=%s", rec.Code, rec.Body.String())
	}

	// Valid email queues confirmation and never echoes email address
	good := bytes.NewBufferString(`{"repo_url":"https://github.com/acme/demo","subpath":"pkg/foo","email":"Dev@Example.com"}`)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/submissions", good))
	if rec.Code != http.StatusAccepted || fs.jobs != 0 {
		t.Fatalf("expected 202 and 0 jobs (awaiting admin approval), got %d jobs=%d body=%s", rec.Code, fs.jobs, rec.Body.String())
	}
	if strings.Contains(strings.ToLower(rec.Body.String()), "dev@example.com") {
		t.Fatalf("submission response leaked submitter email: %s", rec.Body.String())
	}
	var sub model.Submission
	if err := json.Unmarshal(rec.Body.Bytes(), &sub); err != nil || !sub.EmailQueued {
		t.Fatalf("expected email_queued=true, got %+v err=%v", sub, err)
	}
	select {
	case msg := <-fm.sent:
		if msg.To != "dev@example.com" || msg.CanonicalCoord != "github:acme/demo//pkg/foo" {
			t.Fatalf("unexpected email payload: %+v", msg)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for confirmation email")
	}

	// Empty email skips confirmation cleanly
	noEmail := bytes.NewBufferString(`{"repo_url":"https://github.com/acme/noemail"}`)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/submissions", noEmail))
	if rec.Code != http.StatusAccepted {
		t.Fatalf("expected 202, got %d", rec.Code)
	}
	var sub2 model.Submission
	if err := json.Unmarshal(rec.Body.Bytes(), &sub2); err != nil || sub2.EmailQueued {
		t.Fatalf("expected email_queued=false, got %+v err=%v", sub2, err)
	}

	// Mailer failure still returns 202 and honestly sets email_queued=false
	fm.err = io.ErrUnexpectedEOF
	failMail := bytes.NewBufferString(`{"repo_url":"https://github.com/acme/mailfail","email":"dev@example.com"}`)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/submissions", failMail))
	if rec.Code != http.StatusAccepted {
		t.Fatalf("expected 202 even when mailer fails, got %d body=%s", rec.Code, rec.Body.String())
	}
	var sub3 model.Submission
	if err := json.Unmarshal(rec.Body.Bytes(), &sub3); err != nil || sub3.EmailQueued {
		t.Fatalf("expected email_queued=false on mailer failure, got %+v err=%v", sub3, err)
	}
}
