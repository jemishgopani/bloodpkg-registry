package mailer

import (
	"context"
	"strings"
	"testing"
)

func TestValidateEmail(t *testing.T) {
	valid := []struct {
		in   string
		want string
	}{
		{"", ""},
		{"  Dev@Example.COM ", "dev@example.com"},
		{"user+tag@bloodpkg.com", "user+tag@bloodpkg.com"},
	}
	for _, tc := range valid {
		got, err := ValidateEmail(tc.in)
		if err != nil || got != tc.want {
			t.Errorf("ValidateEmail(%q) = (%q, %v), want (%q, nil)", tc.in, got, err, tc.want)
		}
	}

	invalid := []string{
		"not-an-email",
		"Alice <alice@example.com>",
		"bad@localhost",
		"a@b.com\r\nBcc: evil@example.com",
		strings.Repeat("a", 250) + "@example.com",
	}
	for _, in := range invalid {
		if _, err := ValidateEmail(in); err == nil {
			t.Errorf("expected error for %q, got nil", in)
		}
	}
}

func TestRenderStructureAndEscaping(t *testing.T) {
	subject, htmlBody, textBody := RenderSubmissionConfirmation(SubmissionConfirmation{
		To:             "dev@example.com",
		SubmissionID:   "sub-1",
		CanonicalCoord: "github:acme/<script>alert(1)</script>",
		RepoURL:        `javascript:alert(1)`,
		Subpath:        "pkg/<b>x</b>",
		PublicBaseURL:  "https://bloodpkg.com",
	})
	if !strings.Contains(subject, "queued") {
		t.Fatalf("unexpected subject: %s", subject)
	}
	if !strings.Contains(htmlBody, "Package queued for indexing") || !strings.Contains(htmlBody, "max-width:480px") || !strings.Contains(htmlBody, "Browse Index") {
		t.Fatalf("missing required template content")
	}
	if strings.Contains(htmlBody, "<script>") || strings.Contains(htmlBody, "href=\"javascript:") || strings.Contains(htmlBody, "<b>x</b>") {
		t.Fatalf("unsafe HTML or javascript href not neutralized: %s", htmlBody)
	}
	if !strings.Contains(textBody, "Subpath:       pkg/<b>x</b>") || !strings.Contains(textBody, "https://bloodpkg.com/packages") {
		t.Fatalf("unexpected plain text body: %s", textBody)
	}
}

func TestNoopMailerWhenKeyUnset(t *testing.T) {
	m := NewResendMailer("", "")
	if m.Enabled() {
		t.Fatal("expected noop mailer when key is empty")
	}
	id, err := m.SendSubmissionConfirmation(context.Background(), SubmissionConfirmation{To: "dev@example.com"})
	if err != nil || id != "" {
		t.Fatalf("expected empty noop result, got (%q, %v)", id, err)
	}
}

func TestRenderReportAlertEscaping(t *testing.T) {
	subject, htmlBody, textBody := RenderReportAlert(ReportAlert{
		ReportID:       "rep-1",
		PackageName:    "bad",
		CanonicalCoord: "github:acme/bad",
		PackageURL:     "https://bloodpkg.com/p/github/acme/bad",
		VersionRef:     "v1.0.0",
		CommitSHA:      "deadbeef",
		Reason:         "malware",
		ReporterEmail:  "reporter@example.com",
		Details:        "<script>alert(1)</script> suspicious exec",
		PublicBaseURL:  "https://bloodpkg.com",
	})
	if subject != "New package report - bloodpkg" {
		t.Fatalf("unexpected subject: %s", subject)
	}
	if strings.Contains(htmlBody, "<script>") || !strings.Contains(htmlBody, "/admin/reports") || !strings.Contains(htmlBody, "reporter@example.com") {
		t.Fatalf("report alert missing admin/reporter fields or failed to escape details")
	}
	if !strings.Contains(textBody, "https://bloodpkg.com/admin/reports") || !strings.Contains(textBody, "https://bloodpkg.com/p/github/acme/bad") {
		t.Fatalf("plain-text report alert missing expected links")
	}
}

func TestRenderAdminSubmissionAlert(t *testing.T) {
	subj, htmlBody, textBody := RenderAdminSubmissionAlert(AdminSubmissionAlert{
		SubmissionID:   "sub-1",
		CanonicalCoord: "github:acme/demo//pkg/http",
		RepoURL:        "https://github.com/acme/demo",
		Subpath:        "pkg/http",
		SubmitterEmail: "dev@example.com",
		SubmittedAt:    "2026-12-31 03:15:00 UTC",
		Note:           "<b>hello</b>",
		PublicBaseURL:  "https://bloodpkg.com",
	})
	if subj != "New package submission - bloodpkg" {
		t.Fatalf("unexpected subject: %s", subj)
	}
	if strings.Contains(htmlBody, "<b>hello</b>") || !strings.Contains(htmlBody, "/admin/submissions") || !strings.Contains(htmlBody, "https://github.com/acme/demo") {
		t.Fatalf("submission alert missing links or failed to escape note")
	}
	if !strings.Contains(textBody, "pkg/http") || !strings.Contains(textBody, "dev@example.com") {
		t.Fatalf("plain-text submission alert missing subpath or submitter email")
	}
}

func TestRenderSubmissionDecision(t *testing.T) {
	subj, htmlBody, textBody := RenderSubmissionDecision(SubmissionDecision{
		To:             "dev@example.com",
		SubmissionID:   "sub-9",
		CanonicalCoord: "github:acme/lib//pkg/net",
		Decision:       "indexed",
		PackageURL:     "https://bloodpkg.com/p/github/acme/lib?subpath=pkg%2Fnet",
		PublicBaseURL:  "https://bloodpkg.com",
	})
	if !strings.Contains(subj, "now indexed") || !strings.Contains(htmlBody, "View Package") || !strings.Contains(textBody, "subpath=pkg%2Fnet") {
		t.Fatalf("unexpected indexed decision email: subj=%s", subj)
	}

	_, rHTML, rText := RenderSubmissionDecision(SubmissionDecision{
		To:             "dev@example.com",
		SubmissionID:   "sub-10",
		CanonicalCoord: "github:acme/bad",
		Decision:       "rejected",
		Note:           "<img src=x onerror=alert(1)> missing package.blood",
		PublicBaseURL:  "https://bloodpkg.com",
	})
	if strings.Contains(rHTML, "<img ") || !strings.Contains(rText, "missing package.blood") {
		t.Fatalf("rejected decision email did not escape note safely")
	}
}
