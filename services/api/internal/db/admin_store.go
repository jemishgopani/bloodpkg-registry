package db

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/bloodpkg/bloodpkg/services/api/internal/model"
	"github.com/jackc/pgx/v5"
)

type AdminStore interface {
	CreateAdminLoginCode(ctx context.Context, email, codeHash string, expiresAt time.Time) error
	GetLatestActiveLoginCode(ctx context.Context, email string) (id, codeHash string, attempts int, expiresAt time.Time, err error)
	IncrementLoginCodeAttempts(ctx context.Context, id string) error
	MarkLoginCodeUsed(ctx context.Context, id string) error

	CreateAdminSession(ctx context.Context, email, tokenHash, ipHash string, expiresAt time.Time) (model.AdminSession, error)
	GetAdminSessionByTokenHash(ctx context.Context, tokenHash string) (model.AdminSession, error)
	TouchAdminSession(ctx context.Context, id string) error
	DeleteAdminSessionByTokenHash(ctx context.Context, tokenHash string) error

	RecordAuditLog(ctx context.Context, adminEmail, action, targetType, targetID string, detail any) error
	GetAdminDashboard(ctx context.Context) (model.AdminDashboard, error)

	ListAdminSubmissions(ctx context.Context, status string, limit int) ([]model.AdminSubmission, error)
	GetAdminSubmission(ctx context.Context, id string) (model.AdminSubmission, error)
	UpdateSubmissionReview(ctx context.Context, id, status, internalNote, reviewedBy string, markProcessed bool) error

	ListAdminPackages(ctx context.Context, q, visibility, origin string, limit, offset int) (model.AdminPackageList, error)
	GetAdminPackageDetail(ctx context.Context, id string) (model.AdminPackageDetail, error)
	SetPackageVisibility(ctx context.Context, id string, isHidden bool) (model.AdminPackageSummary, error)
	ResetPackageNextSync(ctx context.Context, id string) error

	ListAdminReports(ctx context.Context, status string, limit int) ([]model.AdminReport, error)
	GetAdminReport(ctx context.Context, id string) (model.AdminReport, error)
	UpdateReportStatus(ctx context.Context, id, status, moderatorNote string) error
	GetAdminSyncHealth(ctx context.Context, limit int) (model.AdminSyncHealth, error)
}

func (s *PostgresStore) CreateAdminLoginCode(ctx context.Context, email, codeHash string, expiresAt time.Time) error {
	_, _ = s.pool.Exec(ctx, `UPDATE admin_login_codes SET used_at = NOW() WHERE email = $1 AND used_at IS NULL`, email)
	_, err := s.pool.Exec(ctx, `
		INSERT INTO admin_login_codes (email, code_hash, expires_at)
		VALUES ($1, $2, $3)
	`, email, codeHash, expiresAt)
	return err
}

func (s *PostgresStore) GetLatestActiveLoginCode(ctx context.Context, email string) (id, codeHash string, attempts int, expiresAt time.Time, err error) {
	err = s.pool.QueryRow(ctx, `
		SELECT id, code_hash, attempts, expires_at
		FROM admin_login_codes
		WHERE email = $1 AND used_at IS NULL
		ORDER BY created_at DESC
		LIMIT 1
	`, email).Scan(&id, &codeHash, &attempts, &expiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", 0, time.Time{}, ErrNotFound
	}
	return id, codeHash, attempts, expiresAt, err
}

func (s *PostgresStore) IncrementLoginCodeAttempts(ctx context.Context, id string) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE admin_login_codes
		SET attempts = attempts + 1,
		    used_at = CASE WHEN attempts + 1 >= 5 THEN NOW() ELSE used_at END
		WHERE id = $1
	`, id)
	return err
}

func (s *PostgresStore) MarkLoginCodeUsed(ctx context.Context, id string) error {
	_, err := s.pool.Exec(ctx, `UPDATE admin_login_codes SET used_at = NOW() WHERE id = $1`, id)
	return err
}

func (s *PostgresStore) CreateAdminSession(ctx context.Context, email, tokenHash, ipHash string, expiresAt time.Time) (model.AdminSession, error) {
	var sess model.AdminSession
	err := s.pool.QueryRow(ctx, `
		INSERT INTO admin_sessions (email, token_hash, ip_hash, expires_at)
		VALUES ($1, $2, $3, $4)
		RETURNING id, email, expires_at, created_at, last_seen_at
	`, email, tokenHash, ipHash, expiresAt).Scan(
		&sess.ID, &sess.Email, &sess.ExpiresAt, &sess.CreatedAt, &sess.LastSeenAt,
	)
	return sess, err
}

func (s *PostgresStore) GetAdminSessionByTokenHash(ctx context.Context, tokenHash string) (model.AdminSession, error) {
	var sess model.AdminSession
	err := s.pool.QueryRow(ctx, `
		SELECT id, email, expires_at, created_at, last_seen_at
		FROM admin_sessions
		WHERE token_hash = $1 AND expires_at > NOW()
	`, tokenHash).Scan(&sess.ID, &sess.Email, &sess.ExpiresAt, &sess.CreatedAt, &sess.LastSeenAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.AdminSession{}, ErrNotFound
	}
	return sess, err
}

func (s *PostgresStore) TouchAdminSession(ctx context.Context, id string) error {
	_, err := s.pool.Exec(ctx, `UPDATE admin_sessions SET last_seen_at = NOW() WHERE id = $1`, id)
	return err
}

func (s *PostgresStore) DeleteAdminSessionByTokenHash(ctx context.Context, tokenHash string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM admin_sessions WHERE token_hash = $1`, tokenHash)
	return err
}

func (s *PostgresStore) RecordAuditLog(ctx context.Context, adminEmail, action, targetType, targetID string, detail any) error {
	raw, err := json.Marshal(detail)
	if err != nil {
		raw = []byte("{}")
	}
	_, err = s.pool.Exec(ctx, `
		INSERT INTO admin_audit_logs (admin_email, action, target_type, target_id, detail)
		VALUES ($1, $2, $3, $4, $5)
	`, adminEmail, action, targetType, targetID, raw)
	return err
}

func (s *PostgresStore) GetAdminDashboard(ctx context.Context) (model.AdminDashboard, error) {
	var d model.AdminDashboard
	err := s.pool.QueryRow(ctx, `
		SELECT
			(SELECT COUNT(*) FROM packages),
			(SELECT COUNT(*) FROM packages WHERE is_hidden),
			(SELECT COUNT(*) FROM submission_requests WHERE status IN ('queued', 'processing')),
			(SELECT COUNT(*) FROM packages WHERE last_synced_at >= date_trunc('day', NOW() AT TIME ZONE 'UTC')),
			(SELECT COUNT(*) FROM reports WHERE status = 'open'),
			(SELECT COUNT(*) FROM sync_state WHERE consecutive_failures > 0 OR last_error <> '' OR last_sync_status IN ('error', 'missing')),
			(SELECT COUNT(*) FROM packages WHERE latest_caps_mode = 'parse_failed'),
			(SELECT COUNT(*) FROM tag_mutations)
	`).Scan(
		&d.TotalPackages, &d.HiddenPackages, &d.PendingSubmissions,
		&d.IndexedToday, &d.OpenReports, &d.SyncFailureCount,
		&d.ParseFailureCount, &d.TagMutationCount,
	)
	if err != nil {
		return model.AdminDashboard{}, err
	}

	rows, err := s.pool.Query(ctx, `
		SELECT id, admin_email, action, target_type, target_id, detail, created_at
		FROM admin_audit_logs
		ORDER BY created_at DESC
		LIMIT 20
	`)
	if err != nil {
		return model.AdminDashboard{}, err
	}
	defer rows.Close()
	d.RecentActivity = []model.AdminAuditLog{}
	for rows.Next() {
		var l model.AdminAuditLog
		if err := rows.Scan(&l.ID, &l.AdminEmail, &l.Action, &l.TargetType, &l.TargetID, &l.Detail, &l.CreatedAt); err == nil {
			d.RecentActivity = append(d.RecentActivity, l)
		}
	}
	return d, nil
}

func (s *PostgresStore) ListAdminSubmissions(ctx context.Context, status string, limit int) ([]model.AdminSubmission, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	where := ""
	args := []any{}
	switch status {
	case "", "pending", "queued":
		where = "WHERE status IN ('queued', 'processing')"
	case "all":
		where = ""
	case "indexed", "rejected", "failed":
		args = append(args, status)
		where = fmt.Sprintf("WHERE status = $%d", len(args))
	default:
		where = "WHERE status IN ('queued', 'processing')"
	}
	args = append(args, limit)
	q := fmt.Sprintf(`
		SELECT id, repo_url, canonical_coord, subpath, note, submitter_email,
		       internal_note, reviewed_by, status, error_message, created_at, processed_at
		FROM submission_requests
		%s
		ORDER BY created_at DESC
		LIMIT $%d
	`, where, len(args))
	rows, err := s.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.AdminSubmission{}
	for rows.Next() {
		var sub model.AdminSubmission
		if err := rows.Scan(
			&sub.ID, &sub.RepoURL, &sub.CanonicalCoord, &sub.Subpath, &sub.Note,
			&sub.SubmitterEmail, &sub.InternalNote, &sub.ReviewedBy, &sub.Status,
			&sub.ErrorMessage, &sub.CreatedAt, &sub.ProcessedAt,
		); err == nil {
			out = append(out, sub)
		}
	}
	return out, nil
}

func (s *PostgresStore) GetAdminSubmission(ctx context.Context, id string) (model.AdminSubmission, error) {
	var sub model.AdminSubmission
	err := s.pool.QueryRow(ctx, `
		SELECT id, repo_url, canonical_coord, subpath, note, submitter_email,
		       internal_note, reviewed_by, status, error_message, created_at, processed_at
		FROM submission_requests
		WHERE id = $1
	`, id).Scan(
		&sub.ID, &sub.RepoURL, &sub.CanonicalCoord, &sub.Subpath, &sub.Note,
		&sub.SubmitterEmail, &sub.InternalNote, &sub.ReviewedBy, &sub.Status,
		&sub.ErrorMessage, &sub.CreatedAt, &sub.ProcessedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.AdminSubmission{}, ErrNotFound
	}
	return sub, err
}

func (s *PostgresStore) UpdateSubmissionReview(ctx context.Context, id, status, internalNote, reviewedBy string, markProcessed bool) error {
	ct, err := s.pool.Exec(ctx, `
		UPDATE submission_requests
		SET status = $2,
		    internal_note = $3,
		    reviewed_by = $4,
		    processed_at = CASE WHEN $5 THEN NOW() ELSE processed_at END
		WHERE id = $1
	`, id, status, internalNote, reviewedBy, markProcessed)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *PostgresStore) ListAdminPackages(ctx context.Context, q, visibility, origin string, limit, offset int) (model.AdminPackageList, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	where := []string{"TRUE"}
	args := []any{}
	add := func(v any) string {
		args = append(args, v)
		return fmt.Sprintf("$%d", len(args))
	}
	if qt := strings.TrimSpace(q); qt != "" {
		lp := add("%" + qt + "%")
		where = append(where, fmt.Sprintf("(p.manifest_name ILIKE %s OR p.canonical_coord ILIKE %s OR p.repo ILIKE %s OR p.owner ILIKE %s)", lp, lp, lp, lp))
	}
	switch visibility {
	case "visible":
		where = append(where, "NOT p.is_hidden")
	case "hidden":
		where = append(where, "p.is_hidden")
	}
	switch origin {
	case "official":
		where = append(where, "p.is_official")
	case "community":
		where = append(where, "NOT p.is_official")
	}
	whereSQL := strings.Join(where, " AND ")
	var total int
	if err := s.pool.QueryRow(ctx, fmt.Sprintf("SELECT COUNT(*) FROM packages p WHERE %s", whereSQL), args...).Scan(&total); err != nil {
		return model.AdminPackageList{}, err
	}
	limP := add(limit)
	offP := add(offset)
	rows, err := s.pool.Query(ctx, fmt.Sprintf(`
		SELECT p.id, p.canonical_coord, p.source_host, p.owner, p.repo, p.subpath,
		       p.manifest_name, p.is_official, p.is_hidden, p.is_archived,
		       coalesce(v.git_ref, ''), p.latest_caps_mode, p.latest_has_ffi,
		       p.stars, p.last_synced_at, p.updated_at
		FROM packages p
		LEFT JOIN versions v ON v.id = p.latest_version_id
		WHERE %s
		ORDER BY p.is_hidden DESC, p.updated_at DESC, p.canonical_coord ASC
		LIMIT %s OFFSET %s
	`, whereSQL, limP, offP), args...)
	if err != nil {
		return model.AdminPackageList{}, err
	}
	defer rows.Close()
	items := []model.AdminPackageSummary{}
	for rows.Next() {
		var it model.AdminPackageSummary
		var cm string
		if err := rows.Scan(
			&it.ID, &it.CanonicalCoord, &it.SourceHost, &it.Owner, &it.Repo, &it.Subpath,
			&it.ManifestName, &it.IsOfficial, &it.IsHidden, &it.IsArchived,
			&it.LatestRef, &cm, &it.LatestHasFFI, &it.Stars, &it.LastSyncedAt, &it.UpdatedAt,
		); err == nil {
			it.LatestCapsMode = model.CapsMode(cm)
			items = append(items, it)
		}
	}
	return model.AdminPackageList{Items: items, Total: total}, nil
}

func (s *PostgresStore) GetAdminPackageDetail(ctx context.Context, id string) (model.AdminPackageDetail, error) {
	var d model.AdminPackageDetail
	var cm string
	var latestVerID *string
	var flagsRaw []byte
	err := s.pool.QueryRow(ctx, `
		SELECT p.id, p.canonical_coord, p.source_host, p.owner, p.repo, p.subpath,
		       p.manifest_name, p.is_official, p.is_hidden, p.is_archived,
		       p.latest_caps_mode, p.latest_has_ffi, p.stars, p.last_synced_at, p.updated_at,
		       p.description, p.repo_url, p.homepage_url, p.license_spdx, p.default_branch,
		       p.discovery_source, p.forks, p.open_issues, p.topics,
		       p.repo_created_at, p.last_commit_at, p.created_at, p.trust_flags, p.latest_version_id
		FROM packages p
		WHERE p.id = $1
	`, id).Scan(
		&d.ID, &d.CanonicalCoord, &d.SourceHost, &d.Owner, &d.Repo, &d.Subpath,
		&d.ManifestName, &d.IsOfficial, &d.IsHidden, &d.IsArchived,
		&cm, &d.LatestHasFFI, &d.Stars, &d.LastSyncedAt, &d.UpdatedAt,
		&d.Description, &d.RepoURL, &d.HomepageURL, &d.LicenseSPDX, &d.DefaultBranch,
		&d.DiscoverySource, &d.Forks, &d.OpenIssues, &d.Topics,
		&d.RepoCreatedAt, &d.LastCommitAt, &d.CreatedAt, &flagsRaw, &latestVerID,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.AdminPackageDetail{}, ErrNotFound
	}
	if err != nil {
		return model.AdminPackageDetail{}, err
	}
	d.LatestCapsMode = model.CapsMode(cm)
	if d.Topics == nil {
		d.Topics = []string{}
	}
	d.TrustFlags = []model.TrustFlag{}
	_ = json.Unmarshal(flagsRaw, &d.TrustFlags)
	d.TagMutations = []model.TagMutation{}
	d.AuditHistory = []model.AdminAuditLog{}

	if latestVerID != nil && *latestVerID != "" {
		if vr, err := s.loadVersion(ctx, *latestVerID); err == nil {
			d.LatestVersion = &vr
			d.LatestRef = vr.GitRef
		}
	}

	var ss model.AdminSyncState
	if err := s.pool.QueryRow(ctx, `
		SELECT etag, last_http_status, consecutive_failures, last_checked_at,
		       last_changed_at, last_commit_sha, last_sync_status, next_sync_at, last_error, updated_at
		FROM sync_state WHERE package_id = $1
	`, d.ID).Scan(
		&ss.ETag, &ss.LastHTTPStatus, &ss.ConsecutiveFailures, &ss.LastCheckedAt,
		&ss.LastChangedAt, &ss.LastCommitSHA, &ss.LastSyncStatus, &ss.NextSyncAt, &ss.LastError, &ss.UpdatedAt,
	); err == nil {
		d.SyncState = &ss
	}

	if muts, err := s.loadTagMutations(ctx, d.ID); err == nil {
		d.TagMutations = muts
	}

	rows, err := s.pool.Query(ctx, `
		SELECT id, admin_email, action, target_type, target_id, detail, created_at
		FROM admin_audit_logs
		WHERE target_type = 'package' AND target_id = $1
		ORDER BY created_at DESC
		LIMIT 20
	`, d.ID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var l model.AdminAuditLog
			if err := rows.Scan(&l.ID, &l.AdminEmail, &l.Action, &l.TargetType, &l.TargetID, &l.Detail, &l.CreatedAt); err == nil {
				d.AuditHistory = append(d.AuditHistory, l)
			}
		}
	}
	return d, nil
}

func (s *PostgresStore) SetPackageVisibility(ctx context.Context, id string, isHidden bool) (model.AdminPackageSummary, error) {
	var it model.AdminPackageSummary
	var cm string
	err := s.pool.QueryRow(ctx, `
		UPDATE packages
		SET is_hidden = $2, updated_at = NOW()
		WHERE id = $1
		RETURNING id, canonical_coord, source_host, owner, repo, subpath,
		          manifest_name, is_official, is_hidden, is_archived,
		          latest_caps_mode, latest_has_ffi, stars, last_synced_at, updated_at
	`, id, isHidden).Scan(
		&it.ID, &it.CanonicalCoord, &it.SourceHost, &it.Owner, &it.Repo, &it.Subpath,
		&it.ManifestName, &it.IsOfficial, &it.IsHidden, &it.IsArchived,
		&cm, &it.LatestHasFFI, &it.Stars, &it.LastSyncedAt, &it.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.AdminPackageSummary{}, ErrNotFound
	}
	it.LatestCapsMode = model.CapsMode(cm)
	return it, err
}

func (s *PostgresStore) ResetPackageNextSync(ctx context.Context, id string) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO sync_state (package_id, next_sync_at, updated_at)
		VALUES ($1, NOW(), NOW())
		ON CONFLICT (package_id) DO UPDATE SET etag = '', next_sync_at = NOW(), updated_at = NOW()
	`, id)
	return err
}

func (s *PostgresStore) ListAdminReports(ctx context.Context, status string, limit int) ([]model.AdminReport, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	where := ""
	args := []any{}
	switch status {
	case "", "open":
		where = "WHERE r.status = 'open'"
	case "all":
		where = ""
	case "reviewing", "resolved", "dismissed":
		args = append(args, status)
		where = fmt.Sprintf("WHERE r.status = $%d", len(args))
	default:
		where = "WHERE r.status = 'open'"
	}
	args = append(args, limit)
	q := fmt.Sprintf(`
		SELECT r.id, r.package_id, p.canonical_coord, p.source_host, p.owner, p.repo, p.subpath,
		       p.manifest_name, p.is_hidden, r.version_ref, r.commit_sha, r.reason, r.details,
		       r.status, r.moderator_note, r.created_at, r.resolved_at
		FROM reports r
		JOIN packages p ON p.id = r.package_id
		%s
		ORDER BY r.created_at DESC
		LIMIT $%d
	`, where, len(args))
	rows, err := s.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.AdminReport{}
	for rows.Next() {
		var rep model.AdminReport
		if err := rows.Scan(
			&rep.ID, &rep.PackageID, &rep.CanonicalCoord, &rep.SourceHost, &rep.Owner, &rep.Repo,
			&rep.Subpath, &rep.ManifestName, &rep.IsHidden, &rep.VersionRef, &rep.CommitSHA,
			&rep.Reason, &rep.Details, &rep.Status, &rep.ModeratorNote, &rep.CreatedAt, &rep.ResolvedAt,
		); err == nil {
			out = append(out, rep)
		}
	}
	return out, nil
}

func (s *PostgresStore) GetAdminReport(ctx context.Context, id string) (model.AdminReport, error) {
	var rep model.AdminReport
	err := s.pool.QueryRow(ctx, `
		SELECT r.id, r.package_id, p.canonical_coord, p.source_host, p.owner, p.repo, p.subpath,
		       p.manifest_name, p.is_hidden, r.version_ref, r.commit_sha, r.reason, r.details,
		       r.status, r.moderator_note, r.created_at, r.resolved_at
		FROM reports r
		JOIN packages p ON p.id = r.package_id
		WHERE r.id = $1
	`, id).Scan(
		&rep.ID, &rep.PackageID, &rep.CanonicalCoord, &rep.SourceHost, &rep.Owner, &rep.Repo,
		&rep.Subpath, &rep.ManifestName, &rep.IsHidden, &rep.VersionRef, &rep.CommitSHA,
		&rep.Reason, &rep.Details, &rep.Status, &rep.ModeratorNote, &rep.CreatedAt, &rep.ResolvedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.AdminReport{}, ErrNotFound
	}
	return rep, err
}

func (s *PostgresStore) UpdateReportStatus(ctx context.Context, id, status, moderatorNote string) error {
	markResolved := status == "resolved" || status == "dismissed"
	ct, err := s.pool.Exec(ctx, `
		UPDATE reports
		SET status = $2,
		    moderator_note = $3,
		    resolved_at = CASE WHEN $4 THEN NOW() ELSE NULL END
		WHERE id = $1
	`, id, status, moderatorNote, markResolved)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *PostgresStore) GetAdminSyncHealth(ctx context.Context, limit int) (model.AdminSyncHealth, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	out := model.AdminSyncHealth{
		SyncFailures:    []model.AdminSyncIssue{},
		ParseFailures:   []model.AdminParseFailure{},
		RecentMutations: []model.AdminTagMutation{},
	}

	_ = s.pool.QueryRow(ctx, `
		SELECT
			COUNT(*) FILTER (WHERE last_sync_status = 'ok'),
			COUNT(*) FILTER (WHERE last_sync_status = 'unchanged'),
			COUNT(*) FILTER (WHERE last_sync_status = 'error'),
			COUNT(*) FILTER (WHERE last_sync_status = 'missing'),
			COUNT(*) FILTER (WHERE last_sync_status = 'pending')
		FROM sync_state
	`).Scan(&out.Summary.OK, &out.Summary.Unchanged, &out.Summary.Error, &out.Summary.Missing, &out.Summary.Pending)

	syncRows, err := s.pool.Query(ctx, `
		SELECT ss.package_id, p.canonical_coord, p.manifest_name, p.owner, p.repo, p.subpath,
		       ss.last_http_status, ss.consecutive_failures, ss.last_sync_status,
		       ss.last_checked_at, ss.last_error, ss.next_sync_at, ss.updated_at
		FROM sync_state ss
		JOIN packages p ON p.id = ss.package_id
		WHERE ss.consecutive_failures > 0 OR ss.last_error <> '' OR ss.last_sync_status IN ('error', 'missing')
		ORDER BY (ss.last_sync_status = 'missing') DESC, ss.consecutive_failures DESC, ss.updated_at DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return out, err
	}
	defer syncRows.Close()
	for syncRows.Next() {
		var it model.AdminSyncIssue
		if err := syncRows.Scan(
			&it.PackageID, &it.CanonicalCoord, &it.ManifestName, &it.Owner, &it.Repo, &it.Subpath,
			&it.LastHTTPStatus, &it.ConsecutiveFailures, &it.LastSyncStatus,
			&it.LastCheckedAt, &it.LastError, &it.NextSyncAt, &it.UpdatedAt,
		); err == nil {
			out.SyncFailures = append(out.SyncFailures, it)
		}
	}

	parseRows, err := s.pool.Query(ctx, `
		SELECT p.id, p.canonical_coord, p.manifest_name, coalesce(v.git_ref, ''),
		       coalesce(v.parse_error, ''), p.last_synced_at
		FROM packages p
		LEFT JOIN versions v ON v.id = p.latest_version_id
		WHERE p.latest_caps_mode = 'parse_failed' OR v.parse_status = 'failed'
		ORDER BY p.updated_at DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return out, err
	}
	defer parseRows.Close()
	for parseRows.Next() {
		var it model.AdminParseFailure
		if err := parseRows.Scan(&it.PackageID, &it.CanonicalCoord, &it.ManifestName, &it.LatestRef, &it.ParseError, &it.LastSyncedAt); err == nil {
			out.ParseFailures = append(out.ParseFailures, it)
		}
	}

	mutRows, err := s.pool.Query(ctx, `
		SELECT tm.id, tm.package_id, p.canonical_coord, p.manifest_name,
		       tm.git_ref, tm.previous_sha, tm.new_sha, tm.detected_at
		FROM tag_mutations tm
		JOIN packages p ON p.id = tm.package_id
		ORDER BY tm.detected_at DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return out, err
	}
	defer mutRows.Close()
	for mutRows.Next() {
		var it model.AdminTagMutation
		if err := mutRows.Scan(
			&it.ID, &it.PackageID, &it.CanonicalCoord, &it.ManifestName,
			&it.GitRef, &it.PreviousSHA, &it.NewSHA, &it.DetectedAt,
		); err == nil {
			out.RecentMutations = append(out.RecentMutations, it)
		}
	}

	return out, nil
}
