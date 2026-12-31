package mailer

import (
	"context"
	"errors"
	"fmt"
	"html"
	"net/mail"
	"net/url"
	"strings"

	"github.com/resend/resend-go/v4"
)

const DefaultFrom = "onboarding@resend.dev"

type SubmissionConfirmation struct {
	To             string
	SubmissionID   string
	CanonicalCoord string
	RepoURL        string
	Subpath        string
	PublicBaseURL  string
}

type SubmissionDecision struct {
	To             string
	SubmissionID   string
	CanonicalCoord string
	RepoURL        string
	Subpath        string
	Decision       string // "indexed" | "rejected"
	PackageURL     string
	Note           string
	PublicBaseURL  string
}

type AdminSubmissionAlert struct {
	SubmissionID   string
	CanonicalCoord string
	RepoURL        string
	Subpath        string
	SubmitterEmail string
	Note           string
	SubmittedAt    string
	PublicBaseURL  string
}

type ReportAlert struct {
	ReportID       string
	PackageName    string
	CanonicalCoord string
	PackageURL     string
	VersionRef     string
	CommitSHA      string
	Reason         string
	ReporterEmail  string
	Details        string
	PublicBaseURL  string
}

type Mailer interface {
	Enabled() bool
	SendSubmissionConfirmation(ctx context.Context, msg SubmissionConfirmation) (string, error)
	SendSubmissionDecision(ctx context.Context, msg SubmissionDecision) (string, error)
	SendAdminSubmissionAlert(ctx context.Context, to []string, msg AdminSubmissionAlert) (string, error)
	SendAdminLoginCode(ctx context.Context, to, code, publicBaseURL string) (string, error)
	SendReportAlert(ctx context.Context, to []string, msg ReportAlert) (string, error)
}

// ValidateEmail strictly validates a plain email address (rejecting display names and CRLF).
func ValidateEmail(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}
	if len(trimmed) > 254 {
		return "", errors.New("email address is too long")
	}
	if strings.ContainsAny(trimmed, "\r\n") {
		return "", errors.New("invalid email address")
	}
	addr, err := mail.ParseAddress(trimmed)
	if err != nil || addr.Address != trimmed {
		return "", errors.New("invalid email address")
	}
	parts := strings.Split(trimmed, "@")
	if len(parts) != 2 || parts[0] == "" || !strings.Contains(parts[1], ".") {
		return "", errors.New("invalid email address")
	}
	return strings.ToLower(trimmed), nil
}

func safeAbsoluteHTTPURL(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return ""
	}
	return u.String()
}

type NoopMailer struct{}

func (NoopMailer) Enabled() bool { return false }

func (NoopMailer) SendSubmissionConfirmation(context.Context, SubmissionConfirmation) (string, error) {
	return "", nil
}

func (NoopMailer) SendSubmissionDecision(context.Context, SubmissionDecision) (string, error) {
	return "", nil
}

func (NoopMailer) SendAdminLoginCode(context.Context, string, string, string) (string, error) {
	return "", nil
}

func (NoopMailer) SendAdminSubmissionAlert(context.Context, []string, AdminSubmissionAlert) (string, error) {
	return "", nil
}

func (NoopMailer) SendReportAlert(context.Context, []string, ReportAlert) (string, error) {
	return "", nil
}

type ResendMailer struct {
	client *resend.Client
	from   string
}

func NewResendMailer(apiKey, from string) Mailer {
	apiKey = strings.TrimSpace(apiKey)
	if apiKey == "" {
		return NoopMailer{}
	}
	from = strings.TrimSpace(from)
	if from == "" {
		from = DefaultFrom
	}
	return &ResendMailer{
		client: resend.NewClient(apiKey),
		from:   from,
	}
}

func (m *ResendMailer) Enabled() bool { return true }

func (m *ResendMailer) SendSubmissionConfirmation(ctx context.Context, msg SubmissionConfirmation) (string, error) {
	to, err := ValidateEmail(msg.To)
	if err != nil || to == "" {
		return "", errors.New("valid recipient email is required")
	}

	subject, htmlBody, textBody := RenderSubmissionConfirmation(msg)
	params := &resend.SendEmailRequest{
		From:    m.from,
		To:      []string{to},
		Subject: subject,
		Html:    htmlBody,
		Text:    textBody,
	}
	sent, err := m.client.Emails.SendWithContext(ctx, params)
	if err != nil {
		return "", fmt.Errorf("resend send failed: %w", err)
	}
	return sent.Id, nil
}

func (m *ResendMailer) SendAdminLoginCode(ctx context.Context, to, code, publicBaseURL string) (string, error) {
	cleanTo, err := ValidateEmail(to)
	if err != nil || cleanTo == "" {
		return "", errors.New("valid recipient email is required")
	}
	subject, htmlBody, textBody := RenderAdminLoginCode(code, publicBaseURL)
	params := &resend.SendEmailRequest{
		From:    m.from,
		To:      []string{cleanTo},
		Subject: subject,
		Html:    htmlBody,
		Text:    textBody,
	}
	sent, err := m.client.Emails.SendWithContext(ctx, params)
	if err != nil {
		return "", fmt.Errorf("resend send failed: %w", err)
	}
	return sent.Id, nil
}

func (m *ResendMailer) SendSubmissionDecision(ctx context.Context, msg SubmissionDecision) (string, error) {
	to, err := ValidateEmail(msg.To)
	if err != nil || to == "" {
		return "", errors.New("valid recipient email is required")
	}
	subject, htmlBody, textBody := RenderSubmissionDecision(msg)
	params := &resend.SendEmailRequest{
		From:    m.from,
		To:      []string{to},
		Subject: subject,
		Html:    htmlBody,
		Text:    textBody,
	}
	sent, err := m.client.Emails.SendWithContext(ctx, params)
	if err != nil {
		return "", fmt.Errorf("resend send failed: %w", err)
	}
	return sent.Id, nil
}

func RenderSubmissionDecision(msg SubmissionDecision) (subject, htmlBody, textBody string) {
	base := safeAbsoluteHTTPURL(msg.PublicBaseURL)
	if base == "" {
		base = "https://bloodpkg.com"
	}
	base = strings.TrimRight(base, "/")
	docsURL := base + "/docs"

	isIndexed := strings.EqualFold(msg.Decision, "indexed")
	heading := "Submission not indexed"
	ctaLabel := "Read Indexing Docs &rarr;"
	ctaURL := docsURL
	statusColor := "#e6b46b"
	lead := "Your submission was reviewed and was not added to the public index at this time."
	subject = fmt.Sprintf("bloodpkg.com: update on %s", msg.CanonicalCoord)

	if isIndexed {
		heading = "Package indexed on bloodpkg"
		ctaLabel = "View Package &rarr;"
		if safePkg := safeAbsoluteHTTPURL(msg.PackageURL); safePkg != "" {
			ctaURL = safePkg
		} else {
			ctaURL = base + "/packages"
		}
		statusColor = "#8dd38f"
		lead = "Your submission passed review and has been indexed. Inspect the parsed manifest, declared caps, native ffi status, and SHA-pinned install command on bloodpkg.com."
		subject = fmt.Sprintf("bloodpkg.com: %s is now indexed", msg.CanonicalCoord)
	}

	note := strings.TrimSpace(msg.Note)
	noteBlockHTML := ""
	noteBlockText := ""
	if note != "" {
		noteBlockHTML = fmt.Sprintf(`<div style="margin:16px 0 0;padding:12px;background:#090909;border:1px solid #2a2826;border-left:2px solid %s;color:#d6d2cb;font-size:12px;line-height:1.6;white-space:pre-wrap;word-break:break-word;">%s</div>`, statusColor, html.EscapeString(note))
		noteBlockText = fmt.Sprintf("\nNote:\n%s\n", note)
	}

	escCoord := html.EscapeString(msg.CanonicalCoord)
	escID := html.EscapeString(msg.SubmissionID)
	escBase := html.EscapeString(base)
	escCTA := html.EscapeString(ctaURL)
	escDocs := html.EscapeString(docsURL)
	preheader := html.EscapeString(fmt.Sprintf("%s - %s", heading, msg.CanonicalCoord))

	htmlBody = fmt.Sprintf(`<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width,initial-scale=1">
  <meta name="color-scheme" content="dark">
  <title>%s - bloodpkg.com</title>
</head>
<body style="margin:0;padding:0;background-color:#090909;color:#eceae6;">
  <div style="display:none;font-size:1px;line-height:1px;max-height:0;max-width:0;opacity:0;overflow:hidden;mso-hide:all;">%s</div>
  <table role="presentation" width="100%%" cellpadding="0" cellspacing="0" border="0" style="width:100%%;background-color:#090909;">
    <tr>
      <td align="center" style="padding:32px 16px;">
        <table role="presentation" width="480" cellpadding="0" cellspacing="0" border="0" style="width:100%%;max-width:480px;background-color:#11100f;border:1px solid #2e2c2a;border-top:2px solid #ff4258;font-family:ui-monospace,SFMono-Regular,Menlo,Monaco,Consolas,monospace;">
          <tr>
            <td style="padding:24px;">
              <a href="%s" target="_blank" rel="noopener noreferrer" style="color:#ff4258;text-decoration:none;font-size:13px;font-weight:700;letter-spacing:0.14em;text-transform:uppercase;">BLOODPKG</a>
              <span style="color:#615e59;font-size:11px;letter-spacing:0.06em;">&nbsp;/ review</span>
              <h1 style="margin:16px 0 10px;color:#ffffff;font-size:20px;line-height:1.3;font-weight:700;">%s</h1>
              <p style="margin:0 0 16px;color:#b3afa8;font-size:13px;line-height:1.65;">%s</p>
              <table role="presentation" width="100%%" cellpadding="0" cellspacing="0" border="0" style="width:100%%;border-collapse:collapse;border-top:1px solid #2a2826;">
                <tr>
                  <td style="padding:10px 12px 10px 0;border-bottom:1px solid #22201e;color:#8c8882;font-size:12px;white-space:nowrap;">Coordinate</td>
                  <td style="padding:10px 0;border-bottom:1px solid #22201e;color:#e6d2a2;font-size:12px;word-break:break-all;">%s</td>
                </tr>
                <tr>
                  <td style="padding:10px 12px 10px 0;border-bottom:1px solid #22201e;color:#8c8882;font-size:12px;white-space:nowrap;">Status</td>
                  <td style="padding:10px 0;border-bottom:1px solid #22201e;color:%s;font-size:12px;font-weight:700;text-transform:uppercase;">%s</td>
                </tr>
                <tr>
                  <td style="padding:10px 12px 10px 0;border-bottom:1px solid #22201e;color:#8c8882;font-size:12px;white-space:nowrap;">Submission ID</td>
                  <td style="padding:10px 0;border-bottom:1px solid #22201e;color:#eceae6;font-size:12px;word-break:break-all;">%s</td>
                </tr>
              </table>%s
              <table role="presentation" cellpadding="0" cellspacing="0" border="0" style="margin-top:22px;">
                <tr>
                  <td align="center" bgcolor="#ff4258" style="background-color:#ff4258;">
                    <a href="%s" target="_blank" rel="noopener noreferrer" style="display:inline-block;padding:11px 20px;color:#090909;text-decoration:none;font-size:12px;font-weight:700;letter-spacing:0.08em;text-transform:uppercase;line-height:1;">%s</a>
                  </td>
                </tr>
              </table>
              <p style="margin:20px 0 0;padding-top:14px;border-top:1px solid #22201e;color:#706d67;font-size:11px;line-height:1.6;">
                Experimental unofficial package index for anomalyco/blood. &middot; <a href="%s" target="_blank" rel="noopener noreferrer" style="color:#8c8882;text-decoration:underline;">Docs</a>
              </p>
            </td>
          </tr>
        </table>
      </td>
    </tr>
  </table>
</body>
</html>`, html.EscapeString(heading), preheader, escBase, html.EscapeString(heading), html.EscapeString(lead), escCoord, statusColor, html.EscapeString(msg.Decision), escID, noteBlockHTML, escCTA, ctaLabel, escDocs)

	textBody = fmt.Sprintf(
		"BLOODPKG / review\n%s\n\n%s\n\nCoordinate:    %s\nStatus:        %s\nSubmission ID: %s\n%s\nLink:          %s\nDocs:          %s\n",
		heading, lead, msg.CanonicalCoord, msg.Decision, msg.SubmissionID, noteBlockText, ctaURL, docsURL,
	)
	return subject, htmlBody, textBody
}

func (m *ResendMailer) SendReportAlert(ctx context.Context, to []string, msg ReportAlert) (string, error) {
	recipients := make([]string, 0, len(to))
	for _, raw := range to {
		clean, err := ValidateEmail(raw)
		if err != nil || clean == "" {
			continue
		}
		recipients = append(recipients, clean)
	}
	if len(recipients) == 0 {
		return "", errors.New("at least one valid recipient email is required")
	}
	subject, htmlBody, textBody := RenderReportAlert(msg)
	params := &resend.SendEmailRequest{
		From:    m.from,
		To:      recipients,
		Subject: subject,
		Html:    htmlBody,
		Text:    textBody,
	}
	sent, err := m.client.Emails.SendWithContext(ctx, params)
	if err != nil {
		return "", fmt.Errorf("resend send failed: %w", err)
	}
	return sent.Id, nil
}

func (m *ResendMailer) SendAdminSubmissionAlert(ctx context.Context, to []string, msg AdminSubmissionAlert) (string, error) {
	recipients := make([]string, 0, len(to))
	for _, raw := range to {
		clean, err := ValidateEmail(raw)
		if err != nil || clean == "" {
			continue
		}
		recipients = append(recipients, clean)
	}
	if len(recipients) == 0 {
		return "", errors.New("at least one valid recipient email is required")
	}
	subject, htmlBody, textBody := RenderAdminSubmissionAlert(msg)
	params := &resend.SendEmailRequest{
		From:    m.from,
		To:      recipients,
		Subject: subject,
		Html:    htmlBody,
		Text:    textBody,
	}
	sent, err := m.client.Emails.SendWithContext(ctx, params)
	if err != nil {
		return "", fmt.Errorf("resend send failed: %w", err)
	}
	return sent.Id, nil
}

func RenderAdminSubmissionAlert(msg AdminSubmissionAlert) (subject, htmlBody, textBody string) {
	subject = "New package submission - bloodpkg"
	base := safeAbsoluteHTTPURL(msg.PublicBaseURL)
	if base == "" {
		base = "https://bloodpkg.com"
	}
	base = strings.TrimRight(base, "/")
	adminURL := base + "/admin/submissions"

	escCoord := html.EscapeString(msg.CanonicalCoord)
	escSubpath := html.EscapeString(msg.Subpath)
	if strings.TrimSpace(msg.Subpath) == "" {
		escSubpath = "(root)"
	}
	subpathText := msg.Subpath
	if strings.TrimSpace(subpathText) == "" {
		subpathText = "(root)"
	}
	submitterText := strings.TrimSpace(msg.SubmitterEmail)
	if submitterText == "" {
		submitterText = "(not provided)"
	}
	submittedText := strings.TrimSpace(msg.SubmittedAt)
	if submittedText == "" {
		submittedText = "(unknown)"
	}

	repoHTML := html.EscapeString(msg.RepoURL)
	if safeRepo := safeAbsoluteHTTPURL(msg.RepoURL); safeRepo != "" {
		escHref := html.EscapeString(safeRepo)
		repoHTML = fmt.Sprintf(`<a href="%s" target="_blank" rel="noopener noreferrer" style="color:#ff4258;text-decoration:underline;word-break:break-all;">%s</a>`, escHref, html.EscapeString(msg.RepoURL))
	}

	noteBlockHTML := ""
	noteBlockText := ""
	if n := strings.TrimSpace(msg.Note); n != "" {
		noteBlockHTML = fmt.Sprintf(`<div style="margin:16px 0 0;padding:12px;background:#090909;border:1px solid #2a2826;color:#d6d2cb;font-size:12px;line-height:1.6;white-space:pre-wrap;word-break:break-word;">%s</div>`, html.EscapeString(n))
		noteBlockText = fmt.Sprintf("\nNote:\n%s\n", n)
	}

	escAdminURL := html.EscapeString(adminURL)
	preheader := html.EscapeString(fmt.Sprintf("New package submission: %s", msg.CanonicalCoord))
	htmlBody = fmt.Sprintf(`<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width,initial-scale=1">
  <meta name="color-scheme" content="dark">
  <title>New package submission - bloodpkg</title>
</head>
<body style="margin:0;padding:0;background-color:#090909;color:#eceae6;">
  <div style="display:none;font-size:1px;line-height:1px;max-height:0;max-width:0;opacity:0;overflow:hidden;mso-hide:all;">%s</div>
  <table role="presentation" width="100%%" cellpadding="0" cellspacing="0" border="0" style="width:100%%;background-color:#090909;">
    <tr>
      <td align="center" style="padding:32px 16px;">
        <table role="presentation" width="480" cellpadding="0" cellspacing="0" border="0" style="width:100%%;max-width:480px;background-color:#11100f;border:1px solid #2e2c2a;border-top:2px solid #ff4258;font-family:ui-monospace,SFMono-Regular,Menlo,Monaco,Consolas,monospace;">
          <tr>
            <td style="padding:24px;">
              <div style="color:#ff4258;font-size:13px;font-weight:700;letter-spacing:0.14em;text-transform:uppercase;margin-bottom:14px;">BLOODPKG <span style="color:#615e59;font-weight:400;">/ submissions</span></div>
              <h1 style="margin:0 0 12px;color:#ffffff;font-size:18px;font-weight:700;">New package submission</h1>
              <table role="presentation" width="100%%" cellpadding="0" cellspacing="0" border="0" style="width:100%%;border-collapse:collapse;border-top:1px solid #2a2826;">
                <tr>
                  <td style="padding:9px 12px 9px 0;border-bottom:1px solid #22201e;color:#8c8882;font-size:12px;white-space:nowrap;">Coordinate</td>
                  <td style="padding:9px 0;border-bottom:1px solid #22201e;color:#e6d2a2;font-size:12px;word-break:break-all;">%s</td>
                </tr>
                <tr>
                  <td style="padding:9px 12px 9px 0;border-bottom:1px solid #22201e;color:#8c8882;font-size:12px;white-space:nowrap;">Repository</td>
                  <td style="padding:9px 0;border-bottom:1px solid #22201e;font-size:12px;">%s</td>
                </tr>
                <tr>
                  <td style="padding:9px 12px 9px 0;border-bottom:1px solid #22201e;color:#8c8882;font-size:12px;white-space:nowrap;">Subpath</td>
                  <td style="padding:9px 0;border-bottom:1px solid #22201e;color:#eceae6;font-size:12px;word-break:break-all;">%s</td>
                </tr>
                <tr>
                  <td style="padding:9px 12px 9px 0;border-bottom:1px solid #22201e;color:#8c8882;font-size:12px;white-space:nowrap;">Submitter</td>
                  <td style="padding:9px 0;border-bottom:1px solid #22201e;color:#eceae6;font-size:12px;word-break:break-all;">%s</td>
                </tr>
                <tr>
                  <td style="padding:9px 12px 9px 0;border-bottom:1px solid #22201e;color:#8c8882;font-size:12px;white-space:nowrap;">Submitted</td>
                  <td style="padding:9px 0;border-bottom:1px solid #22201e;color:#eceae6;font-size:12px;">%s</td>
                </tr>
              </table>%s
              <table role="presentation" cellpadding="0" cellspacing="0" border="0" style="margin-top:20px;">
                <tr>
                  <td align="center" bgcolor="#ff4258" style="background-color:#ff4258;">
                    <a href="%s" target="_blank" rel="noopener noreferrer" style="display:inline-block;padding:11px 20px;color:#090909;text-decoration:none;font-size:12px;font-weight:700;letter-spacing:0.08em;text-transform:uppercase;line-height:1;">Open Admin Queue &rarr;</a>
                  </td>
                </tr>
              </table>
            </td>
          </tr>
        </table>
      </td>
    </tr>
  </table>
</body>
</html>`, preheader, escCoord, repoHTML, escSubpath, html.EscapeString(submitterText), html.EscapeString(submittedText), noteBlockHTML, escAdminURL)

	textBody = fmt.Sprintf(
		"BLOODPKG / submissions\nNew package submission\n\n"+
			"Coordinate:  %s\n"+
			"Repository:  %s\n"+
			"Subpath:     %s\n"+
			"Submitter:   %s\n"+
			"Submitted:   %s\n"+
			"%s\n"+
			"Admin queue: %s\n",
		msg.CanonicalCoord, msg.RepoURL, subpathText, submitterText, submittedText, noteBlockText, adminURL,
	)
	return subject, htmlBody, textBody
}

func RenderReportAlert(msg ReportAlert) (subject, htmlBody, textBody string) {
	subject = "New package report - bloodpkg"
	base := safeAbsoluteHTTPURL(msg.PublicBaseURL)
	if base == "" {
		base = "https://bloodpkg.com"
	}
	base = strings.TrimRight(base, "/")
	reportsURL := base + "/admin/reports"

	pkgName := strings.TrimSpace(msg.PackageName)
	if pkgName == "" {
		pkgName = msg.CanonicalCoord
	}
	pkgURL := safeAbsoluteHTTPURL(msg.PackageURL)
	if pkgURL == "" {
		pkgURL = base + "/packages"
	}
	reporterText := strings.TrimSpace(msg.ReporterEmail)
	if reporterText == "" {
		reporterText = "(not provided)"
	}

	escName := html.EscapeString(pkgName)
	escCoord := html.EscapeString(msg.CanonicalCoord)
	escReason := html.EscapeString(msg.Reason)
	escID := html.EscapeString(msg.ReportID)
	escPkgURL := html.EscapeString(pkgURL)
	escReportsURL := html.EscapeString(reportsURL)
	refText := strings.TrimSpace(msg.VersionRef)
	if refText == "" {
		refText = "-"
	}
	shaText := strings.TrimSpace(msg.CommitSHA)
	if shaText == "" {
		shaText = "-"
	}
	detailsText := strings.TrimSpace(msg.Details)
	if detailsText == "" {
		detailsText = "(no additional details provided)"
	}

	preheader := html.EscapeString(fmt.Sprintf("New %s report for %s on bloodpkg.com.", msg.Reason, msg.CanonicalCoord))
	htmlBody = fmt.Sprintf(`<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width,initial-scale=1">
  <meta name="color-scheme" content="dark">
  <title>New package report - bloodpkg</title>
</head>
<body style="margin:0;padding:0;background-color:#090909;color:#eceae6;">
  <div style="display:none;font-size:1px;line-height:1px;max-height:0;max-width:0;opacity:0;overflow:hidden;mso-hide:all;">%s</div>
  <table role="presentation" width="100%%" cellpadding="0" cellspacing="0" border="0" style="width:100%%;background-color:#090909;">
    <tr>
      <td align="center" style="padding:32px 16px;">
        <table role="presentation" width="480" cellpadding="0" cellspacing="0" border="0" style="width:100%%;max-width:480px;background-color:#11100f;border:1px solid #2e2c2a;border-top:2px solid #ff4258;font-family:ui-monospace,SFMono-Regular,Menlo,Monaco,Consolas,monospace;">
          <tr>
            <td style="padding:24px;">
              <div style="color:#ff4258;font-size:13px;font-weight:700;letter-spacing:0.14em;text-transform:uppercase;margin-bottom:14px;">BLOODPKG <span style="color:#615e59;font-weight:400;">/ moderation</span></div>
              <h1 style="margin:0 0 12px;color:#ffffff;font-size:18px;font-weight:700;">New package report</h1>
              <table role="presentation" width="100%%" cellpadding="0" cellspacing="0" border="0" style="width:100%%;border-collapse:collapse;border-top:1px solid #2a2826;">
                <tr>
                  <td style="padding:9px 12px 9px 0;border-bottom:1px solid #22201e;color:#8c8882;font-size:12px;white-space:nowrap;">Package</td>
                  <td style="padding:9px 0;border-bottom:1px solid #22201e;color:#ffffff;font-size:12px;word-break:break-all;"><a href="%s" target="_blank" rel="noopener noreferrer" style="color:#ff4258;text-decoration:underline;">%s</a></td>
                </tr>
                <tr>
                  <td style="padding:9px 12px 9px 0;border-bottom:1px solid #22201e;color:#8c8882;font-size:12px;white-space:nowrap;">Coordinate</td>
                  <td style="padding:9px 0;border-bottom:1px solid #22201e;color:#e6d2a2;font-size:12px;word-break:break-all;">%s</td>
                </tr>
                <tr>
                  <td style="padding:9px 12px 9px 0;border-bottom:1px solid #22201e;color:#8c8882;font-size:12px;white-space:nowrap;">Reason</td>
                  <td style="padding:9px 0;border-bottom:1px solid #22201e;color:#ff4258;font-size:12px;font-weight:700;">%s</td>
                </tr>
                <tr>
                  <td style="padding:9px 12px 9px 0;border-bottom:1px solid #22201e;color:#8c8882;font-size:12px;white-space:nowrap;">Reporter</td>
                  <td style="padding:9px 0;border-bottom:1px solid #22201e;color:#eceae6;font-size:12px;word-break:break-all;">%s</td>
                </tr>
                <tr>
                  <td style="padding:9px 12px 9px 0;border-bottom:1px solid #22201e;color:#8c8882;font-size:12px;white-space:nowrap;">Ref</td>
                  <td style="padding:9px 0;border-bottom:1px solid #22201e;color:#eceae6;font-size:12px;word-break:break-all;">%s</td>
                </tr>
                <tr>
                  <td style="padding:9px 12px 9px 0;border-bottom:1px solid #22201e;color:#8c8882;font-size:12px;white-space:nowrap;">Commit SHA</td>
                  <td style="padding:9px 0;border-bottom:1px solid #22201e;color:#eceae6;font-size:12px;word-break:break-all;">%s</td>
                </tr>
                <tr>
                  <td style="padding:9px 12px 9px 0;border-bottom:1px solid #22201e;color:#8c8882;font-size:12px;white-space:nowrap;">Report ID</td>
                  <td style="padding:9px 0;border-bottom:1px solid #22201e;color:#eceae6;font-size:12px;word-break:break-all;">%s</td>
                </tr>
              </table>
              <div style="margin:16px 0 20px;padding:12px;background:#090909;border:1px solid #2a2826;color:#d6d2cb;font-size:12px;line-height:1.6;white-space:pre-wrap;word-break:break-word;">%s</div>
              <table role="presentation" cellpadding="0" cellspacing="0" border="0">
                <tr>
                  <td align="center" bgcolor="#ff4258" style="background-color:#ff4258;">
                    <a href="%s" target="_blank" rel="noopener noreferrer" style="display:inline-block;padding:11px 20px;color:#090909;text-decoration:none;font-size:12px;font-weight:700;letter-spacing:0.08em;text-transform:uppercase;line-height:1;">Review in Admin &rarr;</a>
                  </td>
                </tr>
              </table>
            </td>
          </tr>
        </table>
      </td>
    </tr>
  </table>
</body>
</html>`, preheader, escPkgURL, escName, escCoord, escReason, html.EscapeString(reporterText), html.EscapeString(refText), html.EscapeString(shaText), escID, html.EscapeString(detailsText), escReportsURL)

	textBody = fmt.Sprintf(
		"BLOODPKG / moderation\nNew package report\n\n"+
			"Package:         %s\n"+
			"Coordinate:      %s\n"+
			"Reason:          %s\n"+
			"Reporter:        %s\n"+
			"Ref:             %s\n"+
			"Commit SHA:      %s\n"+
			"Report ID:       %s\n"+
			"Package page:    %s\n\n"+
			"Details:\n%s\n\n"+
			"Review in Admin: %s\n",
		pkgName, msg.CanonicalCoord, msg.Reason, reporterText, refText, shaText, msg.ReportID, pkgURL, detailsText, reportsURL,
	)
	return subject, htmlBody, textBody
}

func RenderAdminLoginCode(code, publicBaseURL string) (subject, htmlBody, textBody string) {
	subject = fmt.Sprintf("bloodpkg.com admin login code: %s", code)
	base := safeAbsoluteHTTPURL(publicBaseURL)
	if base == "" {
		base = "https://bloodpkg.com"
	}
	base = strings.TrimRight(base, "/")
	loginURL := html.EscapeString(base + "/admin/login")
	escCode := html.EscapeString(code)
	htmlBody = fmt.Sprintf(`<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width,initial-scale=1">
  <meta name="color-scheme" content="dark">
  <title>Admin login code - bloodpkg.com</title>
</head>
<body style="margin:0;padding:0;background-color:#090909;color:#eceae6;">
  <table role="presentation" width="100%%" cellpadding="0" cellspacing="0" border="0" style="width:100%%;background-color:#090909;">
    <tr>
      <td align="center" style="padding:32px 16px;">
        <table role="presentation" width="440" cellpadding="0" cellspacing="0" border="0" style="width:100%%;max-width:440px;background-color:#11100f;border:1px solid #2e2c2a;border-top:2px solid #ff4258;font-family:ui-monospace,SFMono-Regular,Menlo,Monaco,Consolas,monospace;">
          <tr>
            <td style="padding:24px;">
              <div style="color:#ff4258;font-size:13px;font-weight:700;letter-spacing:0.14em;text-transform:uppercase;margin-bottom:16px;">BLOODPKG <span style="color:#615e59;font-weight:400;">/ admin</span></div>
              <h1 style="margin:0 0 12px;color:#ffffff;font-size:18px;font-weight:700;">Your sign-in code</h1>
              <p style="margin:0 0 18px;color:#b3afa8;font-size:13px;line-height:1.6;">Enter this 6-digit code at <a href="%s" style="color:#ff4258;text-decoration:underline;">%s</a>. It expires in 10 minutes.</p>
              <div style="background:#090909;border:1px solid #343230;padding:16px;text-align:center;color:#ffffff;font-size:28px;font-weight:700;letter-spacing:0.3em;">%s</div>
              <p style="margin:18px 0 0;color:#706d67;font-size:11px;line-height:1.5;">If you did not request this code, you can ignore this email.</p>
            </td>
          </tr>
        </table>
      </td>
    </tr>
  </table>
</body>
</html>`, loginURL, loginURL, escCode)
	textBody = fmt.Sprintf("BLOODPKG / admin\n\nYour sign-in code: %s\n\nExpires in 10 minutes.\nSign in at: %s/admin/login\n", code, base)
	return subject, htmlBody, textBody
}

// RenderSubmissionConfirmation builds an email-client-safe, inline-CSS, table-laid-out
// dark confirmation email (~480px centered) with preheader text and a plain-text fallback.
func RenderSubmissionConfirmation(msg SubmissionConfirmation) (subject, htmlBody, textBody string) {
	subject = fmt.Sprintf("bloodpkg.com: queued %s for indexing", msg.CanonicalCoord)

	base := safeAbsoluteHTTPURL(msg.PublicBaseURL)
	if base == "" {
		base = "https://bloodpkg.com"
	}
	base = strings.TrimRight(base, "/")
	packagesURL := base + "/packages"
	docsURL := base + "/docs"

	escBase := html.EscapeString(base)
	escCoord := html.EscapeString(msg.CanonicalCoord)
	escRepoText := html.EscapeString(msg.RepoURL)
	escID := html.EscapeString(msg.SubmissionID)
	escPackagesURL := html.EscapeString(packagesURL)
	escDocsURL := html.EscapeString(docsURL)

	repoCell := fmt.Sprintf(`<span style="color:#eceae6;word-break:break-all;">%s</span>`, escRepoText)
	if safeRepo := safeAbsoluteHTTPURL(msg.RepoURL); safeRepo != "" {
		escRepoHref := html.EscapeString(safeRepo)
		repoCell = fmt.Sprintf(`<a href="%s" target="_blank" rel="noopener noreferrer" style="color:#ff4258;text-decoration:underline;word-break:break-all;">%s</a>`, escRepoHref, escRepoText)
	}

	subpathRow := ""
	subpathText := ""
	if strings.TrimSpace(msg.Subpath) != "" {
		escSub := html.EscapeString(msg.Subpath)
		subpathRow = fmt.Sprintf(`
                <tr>
                  <td style="padding:10px 12px 10px 0;border-bottom:1px solid #22201e;color:#8c8882;font-size:12px;vertical-align:top;white-space:nowrap;">Subpath</td>
                  <td style="padding:10px 0;border-bottom:1px solid #22201e;color:#eceae6;font-size:12px;vertical-align:top;word-break:break-all;">%s</td>
                </tr>`, escSub)
		subpathText = fmt.Sprintf("Subpath:       %s\n", msg.Subpath)
	}

	preheader := html.EscapeString(fmt.Sprintf("Queued %s for indexing on bloodpkg.com (ID: %s).", msg.CanonicalCoord, msg.SubmissionID))

	htmlBody = fmt.Sprintf(`<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width,initial-scale=1">
  <meta name="color-scheme" content="dark">
  <meta name="supported-color-schemes" content="dark">
  <title>Package queued for indexing - bloodpkg.com</title>
</head>
<body style="margin:0;padding:0;background-color:#090909;color:#eceae6;-webkit-text-size-adjust:100%%;-ms-text-size-adjust:100%%;">
  <div style="display:none;font-size:1px;line-height:1px;max-height:0;max-width:0;opacity:0;overflow:hidden;mso-hide:all;">
    %s&#847;&zwnj;&nbsp;&#8199;&shy;&#847;&zwnj;&nbsp;&#8199;&shy;&#847;&zwnj;&nbsp;&#8199;&shy;&#847;&zwnj;&nbsp;&#8199;&shy;
  </div>
  <table role="presentation" width="100%%" cellpadding="0" cellspacing="0" border="0" style="width:100%%;background-color:#090909;margin:0;padding:0;">
    <tr>
      <td align="center" style="padding:32px 16px;">
        <table role="presentation" width="480" cellpadding="0" cellspacing="0" border="0" style="width:100%%;max-width:480px;background-color:#11100f;border:1px solid #2e2c2a;border-top:2px solid #ff4258;font-family:ui-monospace,SFMono-Regular,Menlo,Monaco,Consolas,'Liberation Mono',monospace;">
          <tr>
            <td style="padding:24px 24px 0 24px;">
              <a href="%s" target="_blank" rel="noopener noreferrer" style="color:#ff4258;text-decoration:none;font-size:13px;font-weight:700;letter-spacing:0.14em;text-transform:uppercase;">BLOODPKG</a>
              <span style="color:#615e59;font-size:11px;letter-spacing:0.06em;">&nbsp;/ index</span>
            </td>
          </tr>
          <tr>
            <td style="padding:18px 24px 0 24px;">
              <h1 style="margin:0;color:#ffffff;font-size:20px;line-height:1.3;font-weight:700;letter-spacing:-0.01em;">Package queued for indexing</h1>
            </td>
          </tr>
          <tr>
            <td style="padding:12px 24px 0 24px;color:#b3afa8;font-size:13px;line-height:1.65;">
              Your submission is in the crawl queue. Next, the indexer will fetch <code style="color:#e6d2a2;font-family:ui-monospace,SFMono-Regular,Menlo,Monaco,Consolas,monospace;font-size:12px;">package.blood</code>, resolve the latest Git tag or default branch commit SHA, and record declared <code style="color:#e6d2a2;font-family:ui-monospace,SFMono-Regular,Menlo,Monaco,Consolas,monospace;font-size:12px;">caps</code> and native <code style="color:#e6d2a2;font-family:ui-monospace,SFMono-Regular,Menlo,Monaco,Consolas,monospace;font-size:12px;">ffi</code> metadata. No package code is executed.
            </td>
          </tr>
          <tr>
            <td style="padding:20px 24px 0 24px;">
              <table role="presentation" width="100%%" cellpadding="0" cellspacing="0" border="0" style="width:100%%;border-collapse:collapse;border-top:1px solid #2a2826;">
                <tr>
                  <td style="padding:10px 12px 10px 0;border-bottom:1px solid #22201e;color:#8c8882;font-size:12px;vertical-align:top;white-space:nowrap;">Coordinate</td>
                  <td style="padding:10px 0;border-bottom:1px solid #22201e;color:#e6d2a2;font-size:12px;vertical-align:top;word-break:break-all;">%s</td>
                </tr>
                <tr>
                  <td style="padding:10px 12px 10px 0;border-bottom:1px solid #22201e;color:#8c8882;font-size:12px;vertical-align:top;white-space:nowrap;">Repository</td>
                  <td style="padding:10px 0;border-bottom:1px solid #22201e;font-size:12px;vertical-align:top;">%s</td>
                </tr>%s
                <tr>
                  <td style="padding:10px 12px 10px 0;border-bottom:1px solid #22201e;color:#8c8882;font-size:12px;vertical-align:top;white-space:nowrap;">Submission ID</td>
                  <td style="padding:10px 0;border-bottom:1px solid #22201e;color:#eceae6;font-size:12px;vertical-align:top;word-break:break-all;">%s</td>
                </tr>
              </table>
            </td>
          </tr>
          <tr>
            <td style="padding:24px 24px 0 24px;">
              <table role="presentation" cellpadding="0" cellspacing="0" border="0">
                <tr>
                  <td align="center" bgcolor="#ff4258" style="background-color:#ff4258;">
                    <a href="%s" target="_blank" rel="noopener noreferrer" style="display:inline-block;padding:11px 20px;color:#090909;text-decoration:none;font-size:12px;font-weight:700;letter-spacing:0.08em;text-transform:uppercase;line-height:1;">Browse Index &rarr;</a>
                  </td>
                </tr>
              </table>
            </td>
          </tr>
          <tr>
            <td style="padding:22px 24px 24px 24px;">
              <table role="presentation" width="100%%" cellpadding="0" cellspacing="0" border="0" style="width:100%%;border-top:1px solid #22201e;">
                <tr>
                  <td style="padding-top:14px;color:#706d67;font-size:11px;line-height:1.6;">
                    Experimental unofficial package index for <a href="https://github.com/anomalyco/blood" target="_blank" rel="noopener noreferrer" style="color:#8c8882;text-decoration:underline;">anomalyco/blood</a>. Always inspect source code, caps, and native ffi before use. &middot; <a href="%s" target="_blank" rel="noopener noreferrer" style="color:#8c8882;text-decoration:underline;">Docs</a>
                  </td>
                </tr>
              </table>
            </td>
          </tr>
        </table>
      </td>
    </tr>
  </table>
</body>
</html>`, preheader, escBase, escCoord, repoCell, subpathRow, escID, escPackagesURL, escDocsURL)

	textBody = fmt.Sprintf(
		"BLOODPKG / index\n"+
			"Package queued for indexing\n\n"+
			"Your submission is in the crawl queue. Next, the indexer will fetch\n"+
			"package.blood, resolve the latest Git tag or default branch commit SHA,\n"+
			"and record declared caps and native ffi metadata. No package code is executed.\n\n"+
			"Coordinate:    %s\n"+
			"Repository:    %s\n"+
			"%s"+
			"Submission ID: %s\n\n"+
			"Browse Index:  %s\n"+
			"Docs:          %s\n\n"+
			"--\n"+
			"Experimental unofficial package index for anomalyco/blood.\n"+
			"Always inspect source code, caps, and native ffi before use.\n",
		msg.CanonicalCoord, msg.RepoURL, subpathText, msg.SubmissionID, packagesURL, docsURL,
	)

	return subject, htmlBody, textBody
}
