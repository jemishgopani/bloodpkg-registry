package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/bloodpkg/bloodpkg/services/api/internal/config"
	"github.com/bloodpkg/bloodpkg/services/api/internal/db"
	"github.com/bloodpkg/bloodpkg/services/api/internal/mailer"
	"github.com/bloodpkg/bloodpkg/services/api/internal/model"
)

type fakeAdminStore struct {
	*fakeStore
	codes       map[string]string
	sessions    map[string]model.AdminSession
	submissions map[string]model.AdminSubmission
	pkgHidden   map[string]bool
	reportsMap  map[string]model.AdminReport
	audits      int
}

func newFakeAdminStore() *fakeAdminStore {
	return &fakeAdminStore{
		fakeStore: newFakeStore(),
		codes:     map[string]string{},
		sessions:  map[string]model.AdminSession{},
		submissions: map[string]model.AdminSubmission{
			"sub-1": {
				ID:             "sub-1",
				RepoURL:        "https://github.com/acme/demo",
				CanonicalCoord: "github:acme/demo",
				SubmitterEmail: "dev@example.com",
				Status:         "queued",
			},
			"sub-2": {
				ID:             "sub-2",
				RepoURL:        "https://github.com/acme/spam",
				CanonicalCoord: "github:acme/spam",
				SubmitterEmail: "dev@example.com",
				Status:         "queued",
			},
		},
		pkgHidden: map[string]bool{"pkg-1": false},
		reportsMap: map[string]model.AdminReport{
			"rep-1": {
				ID:             "rep-1",
				PackageID:      "pkg-1",
				CanonicalCoord: "github:anomalyco/blood//pkg/ui",
				SourceHost:     "github",
				Owner:          "anomalyco",
				Repo:           "blood",
				Subpath:        "pkg/ui",
				ManifestName:   "ui",
				Reason:         "tag_tampering",
				Details:        "tag moved",
				Status:         "open",
				CreatedAt:      time.Now().UTC(),
			},
		},
	}
}

func (f *fakeAdminStore) CreateAdminLoginCode(_ context.Context, email, codeHash string, _ time.Time) error {
	f.codes[email] = codeHash
	return nil
}
func (f *fakeAdminStore) GetLatestActiveLoginCode(_ context.Context, email string) (string, string, int, time.Time, error) {
	h, ok := f.codes[email]
	if !ok {
		return "", "", 0, time.Time{}, db.ErrNotFound
	}
	return "code-1", h, 0, time.Now().UTC().Add(10 * time.Minute), nil
}
func (f *fakeAdminStore) IncrementLoginCodeAttempts(context.Context, string) error { return nil }
func (f *fakeAdminStore) MarkLoginCodeUsed(context.Context, string) error          { return nil }
func (f *fakeAdminStore) CreateAdminSession(_ context.Context, email, tokenHash, _ string, exp time.Time) (model.AdminSession, error) {
	s := model.AdminSession{ID: "sess-1", Email: email, ExpiresAt: exp}
	f.sessions[tokenHash] = s
	return s, nil
}
func (f *fakeAdminStore) GetAdminSessionByTokenHash(_ context.Context, tokenHash string) (model.AdminSession, error) {
	s, ok := f.sessions[tokenHash]
	if !ok {
		return model.AdminSession{}, db.ErrNotFound
	}
	return s, nil
}
func (f *fakeAdminStore) TouchAdminSession(context.Context, string) error { return nil }
func (f *fakeAdminStore) DeleteAdminSessionByTokenHash(_ context.Context, h string) error {
	delete(f.sessions, h)
	return nil
}
func (f *fakeAdminStore) RecordAuditLog(context.Context, string, string, string, string, any) error {
	f.audits++
	return nil
}
func (f *fakeAdminStore) GetAdminDashboard(context.Context) (model.AdminDashboard, error) {
	return model.AdminDashboard{TotalPackages: 1, PendingSubmissions: len(f.submissions), RecentActivity: []model.AdminAuditLog{}}, nil
}
func (f *fakeAdminStore) ListAdminSubmissions(context.Context, string, int) ([]model.AdminSubmission, error) {
	out := []model.AdminSubmission{}
	for _, s := range f.submissions {
		out = append(out, s)
	}
	return out, nil
}
func (f *fakeAdminStore) GetAdminSubmission(_ context.Context, id string) (model.AdminSubmission, error) {
	s, ok := f.submissions[id]
	if !ok {
		return model.AdminSubmission{}, db.ErrNotFound
	}
	return s, nil
}
func (f *fakeAdminStore) UpdateSubmissionReview(_ context.Context, id, status, note, by string, _ bool) error {
	s := f.submissions[id]
	s.Status = status
	s.InternalNote = note
	s.ReviewedBy = by
	f.submissions[id] = s
	return nil
}
func (f *fakeAdminStore) ListAdminPackages(context.Context, string, string, string, int, int) (model.AdminPackageList, error) {
	return model.AdminPackageList{Total: 1, Items: []model.AdminPackageSummary{{ID: "pkg-1", ManifestName: "ui", IsHidden: f.pkgHidden["pkg-1"]}}}, nil
}
func (f *fakeAdminStore) GetAdminPackageDetail(_ context.Context, id string) (model.AdminPackageDetail, error) {
	if id != "pkg-1" {
		return model.AdminPackageDetail{}, db.ErrNotFound
	}
	return model.AdminPackageDetail{
		AdminPackageSummary: model.AdminPackageSummary{ID: "pkg-1", CanonicalCoord: "github:anomalyco/blood//pkg/ui", Owner: "anomalyco", Repo: "blood", Subpath: "pkg/ui", IsHidden: f.pkgHidden["pkg-1"]},
	}, nil
}
func (f *fakeAdminStore) SetPackageVisibility(_ context.Context, id string, isHidden bool) (model.AdminPackageSummary, error) {
	f.pkgHidden[id] = isHidden
	return model.AdminPackageSummary{ID: id, IsHidden: isHidden}, nil
}
func (f *fakeAdminStore) ResetPackageNextSync(context.Context, string) error { return nil }
func (f *fakeAdminStore) ListAdminReports(context.Context, string, int) ([]model.AdminReport, error) {
	out := []model.AdminReport{}
	for _, r := range f.reportsMap {
		out = append(out, r)
	}
	return out, nil
}
func (f *fakeAdminStore) GetAdminReport(_ context.Context, id string) (model.AdminReport, error) {
	r, ok := f.reportsMap[id]
	if !ok {
		return model.AdminReport{}, db.ErrNotFound
	}
	return r, nil
}
func (f *fakeAdminStore) UpdateReportStatus(_ context.Context, id, status, note string) error {
	r := f.reportsMap[id]
	r.Status = status
	r.ModeratorNote = note
	f.reportsMap[id] = r
	return nil
}
func (f *fakeAdminStore) GetAdminSyncHealth(context.Context, int) (model.AdminSyncHealth, error) {
	return model.AdminSyncHealth{
		SyncFailures:    []model.AdminSyncIssue{{PackageID: "pkg-1", CanonicalCoord: "github:anomalyco/blood//pkg/ui", ConsecutiveFailures: 2, LastError: "502 bad gateway"}},
		ParseFailures:   []model.AdminParseFailure{},
		RecentMutations: []model.AdminTagMutation{},
	}, nil
}

type otpCaptureMailer struct {
	code      chan string
	alerts    chan mailer.ReportAlert
	decisions chan mailer.SubmissionDecision
}

func (o *otpCaptureMailer) Enabled() bool { return true }
func (o *otpCaptureMailer) SendSubmissionConfirmation(context.Context, mailer.SubmissionConfirmation) (string, error) {
	return "sub-mail", nil
}
func (o *otpCaptureMailer) SendSubmissionDecision(_ context.Context, msg mailer.SubmissionDecision) (string, error) {
	if o.decisions != nil {
		o.decisions <- msg
	}
	return "dec-mail", nil
}
func (o *otpCaptureMailer) SendAdminLoginCode(_ context.Context, _, code, _ string) (string, error) {
	o.code <- code
	return "otp-mail", nil
}
func (o *otpCaptureMailer) SendReportAlert(_ context.Context, _ []string, msg mailer.ReportAlert) (string, error) {
	if o.alerts != nil {
		o.alerts <- msg
	}
	return "rep-mail", nil
}
func (o *otpCaptureMailer) SendAdminSubmissionAlert(context.Context, []string, mailer.AdminSubmissionAlert) (string, error) {
	return "sub-alert-mail", nil
}

func TestAdminAuthAndProtectedRoutes(t *testing.T) {
	st := newFakeAdminStore()
	mc := &otpCaptureMailer{code: make(chan string, 1), alerts: make(chan mailer.ReportAlert, 1), decisions: make(chan mailer.SubmissionDecision, 1)}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	cfg := config.Config{
		AdminEmails:        []string{"admin@bloodpkg.com"},
		AdminSessionSecret: "test-secret",
		PublicBaseURL:      "https://bloodpkg.com",
		IPHashSalt:         "salt",
	}
	h := New(st, cfg, logger, mc)

	// Unauthenticated access rejected
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/admin/dashboard", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d", rec.Code)
	}

	// Non-allowlisted email gets generic 202 and sends NO code
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/admin/auth/request", bytes.NewBufferString(`{"email":"hacker@example.com"}`)))
	if rec.Code != http.StatusAccepted || len(st.codes) != 0 {
		t.Fatalf("expected generic 202 and no code stored, got %d codes=%d", rec.Code, len(st.codes))
	}

	// Allowlisted email gets OTP via mailer
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/admin/auth/request", bytes.NewBufferString(`{"email":"admin@bloodpkg.com"}`)))
	if rec.Code != http.StatusAccepted {
		t.Fatalf("expected 202, got %d", rec.Code)
	}
	var otp string
	select {
	case otp = <-mc.code:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for OTP email")
	}

	// Verify OTP -> session token
	verifyBody, _ := json.Marshal(map[string]string{"email": "admin@bloodpkg.com", "code": otp})
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/admin/auth/verify", bytes.NewBuffer(verifyBody)))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on verify, got %d body=%s", rec.Code, rec.Body.String())
	}
	var vResp struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &vResp)
	if vResp.Token == "" {
		t.Fatal("expected non-empty session token")
	}

	authReq := func(method, target, body string) *http.Request {
		req := httptest.NewRequest(method, target, bytes.NewBufferString(body))
		req.Header.Set("Authorization", "Bearer "+vResp.Token)
		return req
	}

	// Approve submission enqueues job
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, authReq(http.MethodPost, "/v1/admin/submissions/sub-1/approve", `{"internal_note":"looks safe"}`))
	if rec.Code != http.StatusOK || st.jobs != 1 || st.submissions["sub-1"].Status != "processing" {
		t.Fatalf("approve failed: code=%d jobs=%d status=%s", rec.Code, st.jobs, st.submissions["sub-1"].Status)
	}

	// Hide package
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, authReq(http.MethodPost, "/v1/admin/packages/pkg-1/visibility", `{"is_hidden":true}`))
	if rec.Code != http.StatusOK || !st.pkgHidden["pkg-1"] {
		t.Fatalf("hide failed: code=%d hidden=%v", rec.Code, st.pkgHidden["pkg-1"])
	}

	// Trigger re-index
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, authReq(http.MethodPost, "/v1/admin/packages/pkg-1/reindex", `{}`))
	if rec.Code != http.StatusAccepted || st.jobs != 2 {
		t.Fatalf("reindex failed: code=%d jobs=%d", rec.Code, st.jobs)
	}

	// Unauthenticated reports route rejected
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/admin/reports", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on /v1/admin/reports, got %d", rec.Code)
	}

	// Public report creation triggers admin email alert
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/reports", bytes.NewBufferString(`{"canonical_coord":"github:anomalyco/blood//pkg/ui","reason":"malware","details":"bad code"}`)))
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 on create report, got %d", rec.Code)
	}
	select {
	case alert := <-mc.alerts:
		if alert.Reason != "malware" || alert.CanonicalCoord != "github:anomalyco/blood//pkg/ui" {
			t.Fatalf("unexpected alert payload: %+v", alert)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for report alert email")
	}

	// List and resolve report
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, authReq(http.MethodGet, "/v1/admin/reports?status=open", ""))
	if rec.Code != http.StatusOK {
		t.Fatalf("list reports failed: code=%d", rec.Code)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, authReq(http.MethodPost, "/v1/admin/reports/rep-1/resolve", `{"moderator_note":"verified safe"}`))
	if rec.Code != http.StatusOK || st.reportsMap["rep-1"].Status != "resolved" {
		t.Fatalf("resolve report failed: code=%d status=%s", rec.Code, st.reportsMap["rep-1"].Status)
	}
	// Reject submission sends decision email
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, authReq(http.MethodPost, "/v1/admin/submissions/sub-2/reject", `{"internal_note":"missing package.blood"}`))
	if rec.Code != http.StatusOK || st.submissions["sub-2"].Status != "rejected" {
		t.Fatalf("reject failed: code=%d status=%s", rec.Code, st.submissions["sub-2"].Status)
	}
	select {
	case dec := <-mc.decisions:
		if dec.Decision != "rejected" || dec.Note != "missing package.blood" || dec.To != "dev@example.com" {
			t.Fatalf("unexpected decision email: %+v", dec)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for decision email")
	}

	// Sync health route guard and authenticated fetch
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/v1/admin/health", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on /v1/admin/health, got %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, authReq(http.MethodGet, "/v1/admin/health", ""))
	if rec.Code != http.StatusOK {
		t.Fatalf("admin sync health failed: code=%d", rec.Code)
	}

	if st.audits < 6 {
		t.Fatalf("expected audit logs recorded, got %d", st.audits)
	}
}
