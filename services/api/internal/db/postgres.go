package db

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/bloodpkg/bloodpkg/services/api/internal/model"
	"github.com/bloodpkg/bloodpkg/services/api/internal/parser"
	"github.com/bloodpkg/bloodpkg/services/api/internal/trust"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresStore struct {
	pool *pgxpool.Pool
}

func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore {
	return &PostgresStore{pool: pool}
}

func (s *PostgresStore) Ping(ctx context.Context) error {
	return s.pool.Ping(ctx)
}

func encodeCursor(offset int) string {
	return base64.RawURLEncoding.EncodeToString([]byte(strconv.Itoa(offset)))
}

func DecodeCursor(cursor string) int {
	if cursor == "" {
		return 0
	}
	b, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return 0
	}
	n, err := strconv.Atoi(string(b))
	if err != nil || n < 0 {
		return 0
	}
	return n
}

func (s *PostgresStore) SearchPackages(ctx context.Context, p model.SearchParams) (model.SearchResult, error) {
	limit := p.Limit
	if limit <= 0 || limit > 100 {
		limit = 24
	}
	offset := p.Offset
	if offset < 0 {
		offset = 0
	}

	where := []string{"NOT p.is_hidden"}
	args := []any{}
	addArg := func(v any) string {
		args = append(args, v)
		return fmt.Sprintf("$%d", len(args))
	}

	q := strings.TrimSpace(p.Query)
	rankExpr := "0.0"
	if q != "" {
		qp := addArg(q)
		likeArg := addArg("%" + q + "%")
		where = append(where, fmt.Sprintf("(p.search_tsv @@ websearch_to_tsquery('english', %s) OR p.manifest_name ILIKE %s OR p.repo ILIKE %s OR p.canonical_coord ILIKE %s OR similarity(p.manifest_name, %s) > 0.25)", qp, likeArg, likeArg, likeArg, qp))
		rankExpr = fmt.Sprintf("(ts_rank_cd(p.search_tsv, websearch_to_tsquery('english', %s)) * 2.0 + similarity(p.manifest_name, %s))", qp, qp)
	}
	if p.Cap != "" {
		cp := addArg(strings.TrimPrefix(p.Cap, "."))
		where = append(where, fmt.Sprintf("EXISTS (SELECT 1 FROM version_capabilities vc WHERE vc.version_id = p.latest_version_id AND vc.scope = 'runtime' AND vc.capability = %s)", cp))
	}
	if p.CapsMode != "" {
		mp := addArg(p.CapsMode)
		where = append(where, fmt.Sprintf("p.latest_caps_mode = %s", mp))
	}
	if p.Official != nil {
		op := addArg(*p.Official)
		where = append(where, fmt.Sprintf("p.is_official = %s", op))
	}
	if p.FFI != nil {
		fp := addArg(*p.FFI)
		where = append(where, fmt.Sprintf("p.latest_has_ffi = %s", fp))
	}
	if p.License != "" {
		lp := addArg(p.License)
		where = append(where, fmt.Sprintf("LOWER(p.license_spdx) = LOWER(%s)", lp))
	}

	whereSQL := strings.Join(where, " AND ")
	var total int
	countSQL := fmt.Sprintf("SELECT COUNT(*) FROM packages p WHERE %s", whereSQL)
	if err := s.pool.QueryRow(ctx, countSQL, args...).Scan(&total); err != nil {
		return model.SearchResult{}, err
	}

	orderBy := "p.stars DESC, p.last_commit_at DESC NULLS LAST, p.canonical_coord ASC"
	switch p.Sort {
	case "relevance":
		if q != "" {
			orderBy = rankExpr + " DESC, p.stars DESC, p.canonical_coord ASC"
		}
	case "updated":
		orderBy = "p.last_commit_at DESC NULLS LAST, p.stars DESC, p.canonical_coord ASC"
	case "newest":
		orderBy = "p.repo_created_at DESC NULLS LAST, p.created_at DESC, p.canonical_coord ASC"
	case "name":
		orderBy = "p.manifest_name ASC, p.canonical_coord ASC"
	}

	limitP := addArg(limit + 1)
	offsetP := addArg(offset)
	querySQL := fmt.Sprintf(`
		SELECT
			p.id, p.canonical_coord, p.source_host, p.owner, p.repo, p.subpath,
			p.manifest_name, p.description, p.repo_url, p.license_spdx,
			p.stars, p.forks, p.repo_created_at, p.last_commit_at,
			p.is_archived, p.is_official,
			coalesce(v.version_label, ''), coalesce(v.git_ref, ''), coalesce(v.resolved_commit_sha, ''),
			p.latest_caps_mode, p.latest_has_ffi, p.trust_flags, p.discovery_source, p.last_synced_at,
			coalesce((
				SELECT array_agg(vc.capability ORDER BY vc.capability)
				FROM version_capabilities vc
				WHERE vc.version_id = p.latest_version_id AND vc.scope = 'runtime'
			), '{}')
		FROM packages p
		LEFT JOIN versions v ON v.id = p.latest_version_id
		WHERE %s
		ORDER BY %s
		LIMIT %s OFFSET %s
	`, whereSQL, orderBy, limitP, offsetP)

	rows, err := s.pool.Query(ctx, querySQL, args...)
	if err != nil {
		return model.SearchResult{}, err
	}
	defer rows.Close()

	items := []model.PackageSummary{}
	for rows.Next() {
		var it model.PackageSummary
		var flagsRaw []byte
		var capsModeStr string
		if err := rows.Scan(
			&it.ID, &it.CanonicalCoord, &it.SourceHost, &it.Owner, &it.Repo, &it.Subpath,
			&it.ManifestName, &it.Description, &it.RepoURL, &it.LicenseSPDX,
			&it.Stars, &it.Forks, &it.RepoCreatedAt, &it.LastCommitAt,
			&it.IsArchived, &it.IsOfficial,
			&it.LatestVersion, &it.LatestRef, &it.LatestSHA,
			&capsModeStr, &it.LatestHasFFI, &flagsRaw, &it.DiscoverySource, &it.LastSyncedAt,
			&it.LatestCaps,
		); err != nil {
			return model.SearchResult{}, err
		}
		it.LatestCapsMode = model.CapsMode(capsModeStr)
		if it.LatestCaps == nil {
			it.LatestCaps = []string{}
		}
		it.TrustFlags = []model.TrustFlag{}
		if len(flagsRaw) > 0 {
			_ = json.Unmarshal(flagsRaw, &it.TrustFlags)
		}
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		return model.SearchResult{}, err
	}

	nextCursor := ""
	if len(items) > limit {
		items = items[:limit]
		nextCursor = encodeCursor(offset + limit)
	}
	return model.SearchResult{Items: items, Total: total, NextCursor: nextCursor}, nil
}

func (s *PostgresStore) GetPackageByCoord(ctx context.Context, coord string) (model.PackageDetail, error) {
	var d model.PackageDetail
	var flagsRaw []byte
	var capsModeStr string
	var latestVerID *string
	err := s.pool.QueryRow(ctx, `
		SELECT
			p.id, p.canonical_coord, p.source_host, p.owner, p.repo, p.subpath,
			p.manifest_name, p.description, p.repo_url, p.homepage_url, p.license_spdx,
			p.default_branch, p.topics, p.stars, p.forks, p.open_issues,
			p.repo_created_at, p.last_commit_at, p.is_archived, p.is_official,
			p.latest_version_id, p.latest_caps_mode, p.latest_has_ffi, p.trust_flags,
			p.discovery_source, p.readme_markdown, p.readme_path, p.last_synced_at,
			ss.last_checked_at
		FROM packages p
		LEFT JOIN sync_state ss ON ss.package_id = p.id
		WHERE p.canonical_coord = $1 AND NOT p.is_hidden
	`, coord).Scan(
		&d.ID, &d.CanonicalCoord, &d.SourceHost, &d.Owner, &d.Repo, &d.Subpath,
		&d.ManifestName, &d.Description, &d.RepoURL, &d.HomepageURL, &d.LicenseSPDX,
		&d.DefaultBranch, &d.Topics, &d.Stars, &d.Forks, &d.OpenIssues,
		&d.RepoCreatedAt, &d.LastCommitAt, &d.IsArchived, &d.IsOfficial,
		&latestVerID, &capsModeStr, &d.LatestHasFFI, &flagsRaw,
		&d.DiscoverySource, &d.ReadmeMarkdown, &d.ReadmePath, &d.LastSyncedAt,
		&d.LastCheckedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.PackageDetail{}, ErrNotFound
	}
	if err != nil {
		return model.PackageDetail{}, err
	}
	d.LatestCapsMode = model.CapsMode(capsModeStr)
	if d.Topics == nil {
		d.Topics = []string{}
	}
	d.TrustFlags = []model.TrustFlag{}
	if len(flagsRaw) > 0 {
		_ = json.Unmarshal(flagsRaw, &d.TrustFlags)
	}
	d.LatestCaps = []string{}
	d.TagMutations = []model.TagMutation{}

	if latestVerID != nil && *latestVerID != "" {
		vr, err := s.loadVersion(ctx, *latestVerID)
		if err == nil {
			d.LatestDetail = &vr
			d.LatestVersion = vr.VersionLabel
			d.LatestRef = vr.GitRef
			d.LatestSHA = vr.ResolvedCommitSHA
			d.LatestCaps = vr.RuntimeCaps
		}
	}

	coordPrefix := d.CanonicalCoord
	if d.LatestRef != "" {
		d.InstallTag = fmt.Sprintf("blood pkg add %s@%s", coordPrefix, d.LatestRef)
	}
	if d.LatestSHA != "" {
		d.InstallSHA = fmt.Sprintf("blood pkg add %s@%s", coordPrefix, d.LatestSHA)
	}
	if d.IsOfficial && d.Subpath != "" {
		d.InstallTag = fmt.Sprintf("blood pkg add %s", d.ManifestName)
	}

	muts, err := s.loadTagMutations(ctx, d.ID)
	if err == nil {
		d.TagMutations = muts
	}
	return d, nil
}

func (s *PostgresStore) loadVersion(ctx context.Context, versionID string) (model.VersionRecord, error) {
	var v model.VersionRecord
	var parseStatus, capsMode string
	var warnRaw, unloadedRaw, ffiRaw, flagsRaw []byte
	err := s.pool.QueryRow(ctx, `
		SELECT id, version_label, git_ref, resolved_commit_sha, published_at,
		       entry_point, src_dir, compiler_compat, manifest_schema_version,
		       parse_status, parse_error, doc_warnings, unloaded_globs,
		       raw_manifest, manifest_sha256, caps_mode, has_ffi, ffi_summary,
		       trust_flags, is_yanked, is_tag_mutated
		FROM versions WHERE id = $1
	`, versionID).Scan(
		&v.ID, &v.VersionLabel, &v.GitRef, &v.ResolvedCommitSHA, &v.PublishedAt,
		&v.EntryPoint, &v.SrcDir, &v.CompilerCompat, &v.ManifestSchemaVersion,
		&parseStatus, &v.ParseError, &warnRaw, &unloadedRaw,
		&v.RawManifest, &v.ManifestSHA256, &capsMode, &v.HasFFI, &ffiRaw,
		&flagsRaw, &v.IsYanked, &v.IsTagMutated,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.VersionRecord{}, ErrNotFound
	}
	if err != nil {
		return model.VersionRecord{}, err
	}
	v.ParseStatus = model.ParseStatus(parseStatus)
	v.CapsMode = model.CapsMode(capsMode)
	v.DocWarnings = []string{}
	v.UnloadedGlobs = []string{}
	v.RuntimeCaps = []string{}
	v.TestCaps = []string{}
	v.Dependencies = []model.Dependency{}
	v.Grants = []model.Grant{}
	v.TrustFlags = []model.TrustFlag{}
	_ = json.Unmarshal(warnRaw, &v.DocWarnings)
	_ = json.Unmarshal(unloadedRaw, &v.UnloadedGlobs)
	_ = json.Unmarshal(ffiRaw, &v.FFISummary)
	_ = json.Unmarshal(flagsRaw, &v.TrustFlags)

	capRows, err := s.pool.Query(ctx, `SELECT capability, scope FROM version_capabilities WHERE version_id = $1 ORDER BY capability`, versionID)
	if err == nil {
		defer capRows.Close()
		for capRows.Next() {
			var capName, scope string
			if err := capRows.Scan(&capName, &scope); err == nil {
				if scope == "test" {
					v.TestCaps = append(v.TestCaps, capName)
				} else {
					v.RuntimeCaps = append(v.RuntimeCaps, capName)
				}
			}
		}
	}

	depRows, err := s.pool.Query(ctx, `
		SELECT dep_name, dep_scope, source_kind, dep_coord, dep_url, dep_ref, dep_subpath, caps_mode, granted_caps
		FROM dependencies WHERE version_id = $1 ORDER BY dep_scope, dep_name
	`, versionID)
	if err == nil {
		defer depRows.Close()
		for depRows.Next() {
			var dep model.Dependency
			var dCapsMode string
			var gcRaw []byte
			if err := depRows.Scan(&dep.DepName, &dep.Scope, &dep.SourceKind, &dep.DepCoord, &dep.DepURL, &dep.DepRef, &dep.DepSubpath, &dCapsMode, &gcRaw); err == nil {
				dep.CapsMode = model.CapsMode(dCapsMode)
				dep.GrantedCaps = []string{}
				_ = json.Unmarshal(gcRaw, &dep.GrantedCaps)
				v.Dependencies = append(v.Dependencies, dep)
			}
		}
	}

	grantRows, err := s.pool.Query(ctx, `
		SELECT via_path, caps, allow_ffi, allow_callbacks
		FROM version_grants WHERE version_id = $1
	`, versionID)
	if err == nil {
		defer grantRows.Close()
		for grantRows.Next() {
			var g model.Grant
			var viaRaw, capsRaw []byte
			if err := grantRows.Scan(&viaRaw, &capsRaw, &g.AllowFFI, &g.AllowCallbacks); err == nil {
				g.Via = []string{}
				g.Caps = []string{}
				_ = json.Unmarshal(viaRaw, &g.Via)
				_ = json.Unmarshal(capsRaw, &g.Caps)
				v.Grants = append(v.Grants, g)
			}
		}
	}
	return v, nil
}

func (s *PostgresStore) loadTagMutations(ctx context.Context, pkgID string) ([]model.TagMutation, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, git_ref, previous_sha, new_sha, detected_at
		FROM tag_mutations WHERE package_id = $1 ORDER BY detected_at DESC LIMIT 50
	`, pkgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.TagMutation{}
	for rows.Next() {
		var m model.TagMutation
		if err := rows.Scan(&m.ID, &m.GitRef, &m.PreviousSHA, &m.NewSHA, &m.DetectedAt); err == nil {
			out = append(out, m)
		}
	}
	return out, nil
}

func (s *PostgresStore) ListVersions(ctx context.Context, coord string) ([]model.VersionRecord, []model.TagMutation, error) {
	var pkgID string
	err := s.pool.QueryRow(ctx, `SELECT id FROM packages WHERE canonical_coord = $1 AND NOT is_hidden`, coord).Scan(&pkgID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, ErrNotFound
	}
	if err != nil {
		return nil, nil, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id FROM versions WHERE package_id = $1 ORDER BY published_at DESC NULLS LAST, created_at DESC LIMIT 100
	`, pkgID)
	if err != nil {
		return nil, nil, err
	}
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err == nil {
			ids = append(ids, id)
		}
	}
	rows.Close()

	versions := make([]model.VersionRecord, 0, len(ids))
	for _, id := range ids {
		if vr, err := s.loadVersion(ctx, id); err == nil {
			versions = append(versions, vr)
		}
	}
	muts, _ := s.loadTagMutations(ctx, pkgID)
	return versions, muts, nil
}

func (s *PostgresStore) GetVersionByRef(ctx context.Context, coord, ref string) (model.VersionRecord, error) {
	var versionID string
	err := s.pool.QueryRow(ctx, `
		SELECT v.id
		FROM versions v
		JOIN packages p ON p.id = v.package_id
		WHERE p.canonical_coord = $1 AND NOT p.is_hidden AND (v.git_ref = $2 OR v.version_label = $2 OR v.resolved_commit_sha = $2)
		LIMIT 1
	`, coord, ref).Scan(&versionID)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.VersionRecord{}, ErrNotFound
	}
	if err != nil {
		return model.VersionRecord{}, err
	}
	return s.loadVersion(ctx, versionID)
}

func (s *PostgresStore) ListDependents(ctx context.Context, coord string) ([]model.DependentSummary, error) {
	var manifestName string
	var isOfficial bool
	err := s.pool.QueryRow(ctx, `SELECT manifest_name, is_official FROM packages WHERE canonical_coord = $1 AND NOT is_hidden`, coord).Scan(&manifestName, &isOfficial)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT DISTINCT p.canonical_coord, p.manifest_name, p.owner, p.repo, p.subpath,
		       d.dep_scope, d.granted_caps, p.is_official, p.stars
		FROM dependencies d
		JOIN packages p ON p.latest_version_id = d.version_id
		WHERE NOT p.is_hidden
		  AND p.canonical_coord <> $1
		  AND (d.dep_coord = $1 OR ($3 AND d.dep_name = $2 AND d.source_kind IN ('blood', 'workspace')))
		ORDER BY p.stars DESC, p.canonical_coord ASC
		LIMIT 100
	`, coord, manifestName, isOfficial)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.DependentSummary{}
	for rows.Next() {
		var dep model.DependentSummary
		var gcRaw []byte
		if err := rows.Scan(&dep.CanonicalCoord, &dep.ManifestName, &dep.Owner, &dep.Repo, &dep.Subpath, &dep.DepScope, &gcRaw, &dep.IsOfficial, &dep.Stars); err == nil {
			dep.GrantedCaps = []string{}
			_ = json.Unmarshal(gcRaw, &dep.GrantedCaps)
			out = append(out, dep)
		}
	}
	return out, nil
}

func (s *PostgresStore) GetStats(ctx context.Context) (model.Stats, error) {
	var st model.Stats
	err := s.pool.QueryRow(ctx, `
		SELECT
			COUNT(*) FILTER (WHERE NOT is_hidden),
			COUNT(*) FILTER (WHERE NOT is_hidden AND is_official),
			COUNT(*) FILTER (WHERE NOT is_hidden AND latest_caps_mode = 'empty_restricted' AND NOT latest_has_ffi),
			COUNT(*) FILTER (WHERE NOT is_hidden AND latest_has_ffi),
			COUNT(*) FILTER (WHERE NOT is_hidden AND latest_caps_mode = 'omitted_all_local_none_fetched'),
			(SELECT COUNT(*) FROM versions),
			(SELECT COUNT(*) FROM tag_mutations),
			(SELECT COUNT(*) FROM reports WHERE status = 'open'),
			MAX(last_synced_at)
		FROM packages
	`).Scan(
		&st.TotalPackages, &st.OfficialPackages, &st.PurePackages,
		&st.FFIPackages, &st.OmittedCapsCount, &st.TotalVersions,
		&st.TagMutations, &st.OpenReports, &st.LastSyncedAt,
	)
	return st, err
}

func (s *PostgresStore) ListIndexEntries(ctx context.Context) ([]model.IndexEntry, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT p.canonical_coord, p.manifest_name, coalesce(v.version_label, ''), coalesce(v.git_ref, ''),
		       coalesce(v.resolved_commit_sha, ''), p.latest_caps_mode, p.latest_has_ffi, p.is_official, p.stars,
		       coalesce((
		           SELECT array_agg(vc.capability ORDER BY vc.capability)
		           FROM version_capabilities vc
		           WHERE vc.version_id = p.latest_version_id AND vc.scope = 'runtime'
		       ), '{}')
		FROM packages p
		LEFT JOIN versions v ON v.id = p.latest_version_id
		WHERE NOT p.is_hidden
		ORDER BY p.is_official DESC, p.stars DESC, p.canonical_coord ASC
		LIMIT 5000
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.IndexEntry{}
	for rows.Next() {
		var e model.IndexEntry
		var cm string
		if err := rows.Scan(&e.Coord, &e.Name, &e.Version, &e.Ref, &e.SHA, &cm, &e.HasFFI, &e.Official, &e.Stars, &e.Caps); err == nil {
			e.CapsMode = model.CapsMode(cm)
			if e.Caps == nil {
				e.Caps = []string{}
			}
			out = append(out, e)
		}
	}
	return out, nil
}

func (s *PostgresStore) ListRecentTagMutations(ctx context.Context, limit int) ([]model.TagMutationFeedItem, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	rows, err := s.pool.Query(ctx, `
		SELECT tm.id, p.canonical_coord, p.source_host, p.owner, p.repo, p.subpath,
		       p.manifest_name, tm.git_ref, tm.previous_sha, tm.new_sha, tm.detected_at
		FROM tag_mutations tm
		JOIN packages p ON p.id = tm.package_id
		WHERE NOT p.is_hidden
		ORDER BY tm.detected_at DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []model.TagMutationFeedItem{}
	for rows.Next() {
		var it model.TagMutationFeedItem
		if err := rows.Scan(
			&it.ID, &it.CanonicalCoord, &it.SourceHost, &it.Owner, &it.Repo, &it.Subpath,
			&it.ManifestName, &it.GitRef, &it.PreviousSHA, &it.NewSHA, &it.DetectedAt,
		); err == nil {
			out = append(out, it)
		}
	}
	return out, nil
}

func (s *PostgresStore) CreateSubmission(ctx context.Context, repoURL, coord, subpath, note, submitterEmail, submitterHash string) (model.Submission, error) {
	var sub model.Submission
	sub.SubmitterEmail = submitterEmail
	err := s.pool.QueryRow(ctx, `
		INSERT INTO submission_requests (repo_url, canonical_coord, subpath, note, submitter_email, submitter_hash, status)
		VALUES ($1, $2, $3, $4, $5, $6, 'queued')
		RETURNING id, repo_url, canonical_coord, subpath, note, status, created_at
	`, repoURL, coord, subpath, note, submitterEmail, submitterHash).Scan(
		&sub.ID, &sub.RepoURL, &sub.CanonicalCoord, &sub.Subpath, &sub.Note, &sub.Status, &sub.CreatedAt,
	)
	return sub, err
}

func (s *PostgresStore) CreateReport(ctx context.Context, coord, versionRef, commitSHA, reason, details, reporterHash string) (model.Report, error) {
	var pkgID string
	err := s.pool.QueryRow(ctx, `SELECT id FROM packages WHERE canonical_coord = $1`, coord).Scan(&pkgID)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Report{}, ErrNotFound
	}
	if err != nil {
		return model.Report{}, err
	}
	var rep model.Report
	rep.CanonicalCoord = coord
	err = s.pool.QueryRow(ctx, `
		INSERT INTO reports (package_id, version_ref, commit_sha, reason, details, reporter_hash)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, package_id, version_ref, commit_sha, reason, details, status, created_at
	`, pkgID, versionRef, commitSHA, reason, details, reporterHash).Scan(
		&rep.ID, &rep.PackageID, &rep.VersionRef, &rep.CommitSHA, &rep.Reason, &rep.Details, &rep.Status, &rep.CreatedAt,
	)
	return rep, err
}

func (s *PostgresStore) UpsertPackageSnapshot(ctx context.Context, snap model.PackageSnapshot) (bool, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)

	if snap.Topics == nil {
		snap.Topics = []string{}
	}
	now := time.Now().UTC()
	var pkgID string
	err = tx.QueryRow(ctx, `
		INSERT INTO packages (
			canonical_coord, source_host, owner, repo, subpath, manifest_name,
			description, repo_url, homepage_url, license_spdx, default_branch,
			topics, stars, forks, open_issues, repo_created_at, last_commit_at,
			is_archived, is_official, discovery_source, readme_markdown, readme_path,
			last_synced_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6,
			$7, $8, $9, $10, $11,
			$12, $13, $14, $15, $16, $17,
			$18, $19, $20, $21, $22,
			$23, $23
		)
		ON CONFLICT (canonical_coord) DO UPDATE SET
			manifest_name = EXCLUDED.manifest_name,
			description = CASE WHEN EXCLUDED.description <> '' THEN EXCLUDED.description ELSE packages.description END,
			homepage_url = EXCLUDED.homepage_url,
			license_spdx = EXCLUDED.license_spdx,
			default_branch = EXCLUDED.default_branch,
			topics = EXCLUDED.topics,
			stars = EXCLUDED.stars,
			forks = EXCLUDED.forks,
			open_issues = EXCLUDED.open_issues,
			repo_created_at = coalesce(EXCLUDED.repo_created_at, packages.repo_created_at),
			last_commit_at = coalesce(EXCLUDED.last_commit_at, packages.last_commit_at),
			is_archived = EXCLUDED.is_archived,
			is_official = packages.is_official OR EXCLUDED.is_official,
			readme_markdown = CASE WHEN EXCLUDED.readme_markdown <> '' THEN EXCLUDED.readme_markdown ELSE packages.readme_markdown END,
			readme_path = CASE WHEN EXCLUDED.readme_path <> '' THEN EXCLUDED.readme_path ELSE packages.readme_path END,
			last_synced_at = EXCLUDED.last_synced_at,
			updated_at = EXCLUDED.updated_at
		RETURNING id
	`,
		snap.CanonicalCoord, snap.SourceHost, snap.Owner, snap.Repo, snap.Subpath, snap.ManifestName,
		snap.Description, snap.RepoURL, snap.HomepageURL, snap.LicenseSPDX, snap.DefaultBranch,
		snap.Topics, snap.Stars, snap.Forks, snap.OpenIssues, snap.RepoCreatedAt, snap.LastCommitAt,
		snap.IsArchived, snap.IsOfficial, snap.DiscoverySource, snap.ReadmeMarkdown, snap.ReadmePath,
		now,
	).Scan(&pkgID)
	if err != nil {
		return false, err
	}

	v := snap.Version
	tagMutated := false
	var prevSHA string
	err = tx.QueryRow(ctx, `SELECT resolved_commit_sha FROM versions WHERE package_id = $1 AND git_ref = $2`, pkgID, v.GitRef).Scan(&prevSHA)
	if err == nil && prevSHA != "" && prevSHA != v.ResolvedCommitSHA && v.GitRef != snap.DefaultBranch {
		tagMutated = true
		v.IsTagMutated = true
		if _, err := tx.Exec(ctx, `
			INSERT INTO tag_mutations (package_id, git_ref, previous_sha, new_sha, detected_at)
			VALUES ($1, $2, $3, $4, $5)
		`, pkgID, v.GitRef, prevSHA, v.ResolvedCommitSHA, now); err != nil {
			return false, err
		}
	}

	v.TrustFlags = trust.ComputeTrustFlags(snap.RepoCreatedAt, snap.IsArchived, v, now)
	warnJSON, _ := json.Marshal(nonNilSlice(v.DocWarnings))
	unloadedJSON, _ := json.Marshal(nonNilSlice(v.UnloadedGlobs))
	ffiJSON, _ := json.Marshal(v.FFISummary)
	flagsJSON, _ := json.Marshal(v.TrustFlags)

	var versionID string
	err = tx.QueryRow(ctx, `
		INSERT INTO versions (
			package_id, version_label, git_ref, resolved_commit_sha, published_at,
			entry_point, src_dir, compiler_compat, manifest_schema_version,
			parse_status, parse_error, doc_warnings, unloaded_globs,
			raw_manifest, manifest_sha256, caps_mode, has_ffi, ffi_summary,
			trust_flags, is_yanked, is_tag_mutated, updated_at
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9,
			$10, $11, $12, $13,
			$14, $15, $16, $17, $18,
			$19, $20, $21, $22
		)
		ON CONFLICT (package_id, git_ref) DO UPDATE SET
			version_label = EXCLUDED.version_label,
			resolved_commit_sha = EXCLUDED.resolved_commit_sha,
			published_at = coalesce(EXCLUDED.published_at, versions.published_at),
			entry_point = EXCLUDED.entry_point,
			src_dir = EXCLUDED.src_dir,
			compiler_compat = EXCLUDED.compiler_compat,
			manifest_schema_version = EXCLUDED.manifest_schema_version,
			parse_status = EXCLUDED.parse_status,
			parse_error = EXCLUDED.parse_error,
			doc_warnings = EXCLUDED.doc_warnings,
			unloaded_globs = EXCLUDED.unloaded_globs,
			raw_manifest = EXCLUDED.raw_manifest,
			manifest_sha256 = EXCLUDED.manifest_sha256,
			caps_mode = EXCLUDED.caps_mode,
			has_ffi = EXCLUDED.has_ffi,
			ffi_summary = EXCLUDED.ffi_summary,
			trust_flags = EXCLUDED.trust_flags,
			is_tag_mutated = versions.is_tag_mutated OR EXCLUDED.is_tag_mutated,
			updated_at = EXCLUDED.updated_at
		RETURNING id
	`,
		pkgID, v.VersionLabel, v.GitRef, v.ResolvedCommitSHA, v.PublishedAt,
		v.EntryPoint, v.SrcDir, v.CompilerCompat, v.ManifestSchemaVersion,
		string(v.ParseStatus), v.ParseError, warnJSON, unloadedJSON,
		v.RawManifest, v.ManifestSHA256, string(v.CapsMode), v.HasFFI, ffiJSON,
		flagsJSON, v.IsYanked, v.IsTagMutated, now,
	).Scan(&versionID)
	if err != nil {
		return false, err
	}

	if _, err := tx.Exec(ctx, `DELETE FROM version_capabilities WHERE version_id = $1`, versionID); err != nil {
		return false, err
	}
	for _, c := range v.RuntimeCaps {
		if _, err := tx.Exec(ctx, `INSERT INTO version_capabilities (version_id, capability, scope) VALUES ($1, $2, 'runtime') ON CONFLICT DO NOTHING`, versionID, c); err != nil {
			return false, err
		}
	}
	for _, c := range v.TestCaps {
		if _, err := tx.Exec(ctx, `INSERT INTO version_capabilities (version_id, capability, scope) VALUES ($1, $2, 'test') ON CONFLICT DO NOTHING`, versionID, c); err != nil {
			return false, err
		}
	}

	if _, err := tx.Exec(ctx, `DELETE FROM dependencies WHERE version_id = $1`, versionID); err != nil {
		return false, err
	}
	for _, dep := range v.Dependencies {
		gcJSON, _ := json.Marshal(nonNilSlice(dep.GrantedCaps))
		if _, err := tx.Exec(ctx, `
			INSERT INTO dependencies (version_id, dep_name, dep_scope, source_kind, dep_coord, dep_url, dep_ref, dep_subpath, caps_mode, granted_caps)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		`, versionID, dep.DepName, dep.Scope, dep.SourceKind, dep.DepCoord, dep.DepURL, dep.DepRef, dep.DepSubpath, string(dep.CapsMode), gcJSON); err != nil {
			return false, err
		}
	}

	if _, err := tx.Exec(ctx, `DELETE FROM version_grants WHERE version_id = $1`, versionID); err != nil {
		return false, err
	}
	for _, g := range v.Grants {
		viaJSON, _ := json.Marshal(nonNilSlice(g.Via))
		capsJSON, _ := json.Marshal(nonNilSlice(g.Caps))
		if _, err := tx.Exec(ctx, `
			INSERT INTO version_grants (version_id, via_path, caps, allow_ffi, allow_callbacks)
			VALUES ($1, $2, $3, $4, $5)
		`, versionID, viaJSON, capsJSON, g.AllowFFI, g.AllowCallbacks); err != nil {
			return false, err
		}
	}

	if _, err := tx.Exec(ctx, `
		UPDATE packages SET
			latest_version_id = $2,
			latest_caps_mode = $3,
			latest_has_ffi = $4,
			trust_flags = $5
		WHERE id = $1
	`, pkgID, versionID, string(v.CapsMode), v.HasFFI, flagsJSON); err != nil {
		return false, err
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO sync_state (
			package_id, etag, last_http_status, consecutive_failures,
			next_sync_at, last_error, last_checked_at, last_changed_at,
			last_commit_sha, last_sync_status, updated_at
		)
		VALUES ($1, $2, $3, 0, $4, '', $5, $5, $6, 'ok', $5)
		ON CONFLICT (package_id) DO UPDATE SET
			etag = CASE WHEN EXCLUDED.etag <> '' THEN EXCLUDED.etag ELSE sync_state.etag END,
			last_http_status = EXCLUDED.last_http_status,
			consecutive_failures = 0,
			next_sync_at = EXCLUDED.next_sync_at,
			last_error = '',
			last_checked_at = EXCLUDED.last_checked_at,
			last_changed_at = EXCLUDED.last_changed_at,
			last_commit_sha = CASE WHEN EXCLUDED.last_commit_sha <> '' THEN EXCLUDED.last_commit_sha ELSE sync_state.last_commit_sha END,
			last_sync_status = 'ok',
			updated_at = EXCLUDED.updated_at
	`, pkgID, snap.ETag, snap.HTTPStatus, now.Add(6*time.Hour), now, v.ResolvedCommitSHA); err != nil {
		return false, err
	}

	if _, err := tx.Exec(ctx, `
		UPDATE packages SET is_unavailable = FALSE, unavailable_reason = '' WHERE id = $1
	`, pkgID); err != nil {
		return false, err
	}

	return tagMutated, tx.Commit(ctx)
}

func (s *PostgresStore) ListDueSyncCoords(ctx context.Context, limit int) ([]SyncTarget, error) {
	return s.ListDueSyncTargets(ctx, limit, false)
}

func (s *PostgresStore) ListDueSyncTargets(ctx context.Context, limit int, force bool) ([]SyncTarget, error) {
	if limit <= 0 {
		limit = 20
	}
	where := "WHERE NOT p.is_hidden AND (ss.last_checked_at IS NULL OR ss.next_sync_at IS NULL OR ss.next_sync_at <= NOW())"
	if force {
		where = "WHERE NOT p.is_hidden"
	}
	rows, err := s.pool.Query(ctx, fmt.Sprintf(`
		SELECT p.id, p.canonical_coord, p.owner, p.repo, p.subpath,
		       coalesce(ss.etag, ''), coalesce(v.resolved_commit_sha, ''),
		       coalesce(p.default_branch, 'main'), coalesce(p.discovery_source, 'scheduled_sync')
		FROM packages p
		LEFT JOIN sync_state ss ON ss.package_id = p.id
		LEFT JOIN versions v ON v.id = p.latest_version_id
		%s
		ORDER BY (ss.last_checked_at IS NOT NULL) ASC, coalesce(ss.last_checked_at, 'epoch'::timestamptz) ASC, p.canonical_coord ASC
		LIMIT $1
	`, where), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SyncTarget
	for rows.Next() {
		var t SyncTarget
		if err := rows.Scan(
			&t.PackageID, &t.CanonicalCoord, &t.Owner, &t.Repo, &t.Subpath,
			&t.ETag, &t.LatestSHA, &t.DefaultBranch, &t.DiscoverySource,
		); err == nil {
			out = append(out, t)
		}
	}
	return out, nil
}

func (s *PostgresStore) GetSyncTargetByCoord(ctx context.Context, coord string) (SyncTarget, error) {
	var t SyncTarget
	err := s.pool.QueryRow(ctx, `
		SELECT p.id, p.canonical_coord, p.owner, p.repo, p.subpath,
		       coalesce(ss.etag, ''), coalesce(v.resolved_commit_sha, ''),
		       coalesce(p.default_branch, 'main'), coalesce(p.discovery_source, 'scheduled_sync')
		FROM packages p
		LEFT JOIN sync_state ss ON ss.package_id = p.id
		LEFT JOIN versions v ON v.id = p.latest_version_id
		WHERE p.canonical_coord = $1
	`, coord).Scan(
		&t.PackageID, &t.CanonicalCoord, &t.Owner, &t.Repo, &t.Subpath,
		&t.ETag, &t.LatestSHA, &t.DefaultBranch, &t.DiscoverySource,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return SyncTarget{}, ErrNotFound
	}
	return t, err
}

func (s *PostgresStore) RecordSyncOutcome(ctx context.Context, out SyncOutcome) error {
	now := time.Now().UTC()
	next := out.NextSyncAt
	if next.IsZero() {
		next = now.Add(6 * time.Hour)
	}
	isFailure := out.Status == "error" || out.Status == "missing"
	var changedAt any
	if out.Changed {
		changedAt = now
	}
	if _, err := s.pool.Exec(ctx, `
		INSERT INTO sync_state (
			package_id, etag, last_http_status, consecutive_failures,
			next_sync_at, last_error, last_checked_at, last_changed_at,
			last_commit_sha, last_sync_status, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $7)
		ON CONFLICT (package_id) DO UPDATE SET
			etag = CASE WHEN EXCLUDED.etag <> '' THEN EXCLUDED.etag ELSE sync_state.etag END,
			last_http_status = CASE WHEN EXCLUDED.last_http_status > 0 THEN EXCLUDED.last_http_status ELSE sync_state.last_http_status END,
			consecutive_failures = CASE WHEN $11 THEN sync_state.consecutive_failures + 1 ELSE 0 END,
			next_sync_at = EXCLUDED.next_sync_at,
			last_error = CASE WHEN $11 THEN EXCLUDED.last_error ELSE '' END,
			last_checked_at = EXCLUDED.last_checked_at,
			last_changed_at = CASE WHEN $8::timestamptz IS NOT NULL THEN $8::timestamptz ELSE sync_state.last_changed_at END,
			last_commit_sha = CASE WHEN EXCLUDED.last_commit_sha <> '' THEN EXCLUDED.last_commit_sha ELSE sync_state.last_commit_sha END,
			last_sync_status = EXCLUDED.last_sync_status,
			updated_at = EXCLUDED.updated_at
	`, out.PackageID, out.ETag, out.HTTPStatus, boolToInt(isFailure), next, out.ErrorMsg, now, changedAt, out.CommitSHA, out.Status, isFailure); err != nil {
		return err
	}

	// Mark unavailability softly without overwriting admin is_hidden.
	switch out.Status {
	case "missing":
		_, _ = s.pool.Exec(ctx, `
			UPDATE packages SET is_unavailable = TRUE, unavailable_reason = $2 WHERE id = $1
		`, out.PackageID, out.ErrorMsg)
	case "ok", "unchanged":
		_, _ = s.pool.Exec(ctx, `
			UPDATE packages SET is_unavailable = FALSE, unavailable_reason = '' WHERE id = $1
		`, out.PackageID)
	}
	return nil
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func (s *PostgresStore) MarkSubmissionStatus(ctx context.Context, id, status, errMsg string) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE submission_requests
		SET status = $2, error_message = $3, processed_at = CASE WHEN $2 IN ('indexed', 'failed', 'rejected') THEN NOW() ELSE processed_at END
		WHERE id = $1
	`, id, status, errMsg)
	return err
}

func (s *PostgresStore) ReparseAll(ctx context.Context, now time.Time) (int, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT v.id, v.package_id, v.raw_manifest, v.is_tag_mutated, p.repo_created_at, p.is_archived
		FROM versions v
		JOIN packages p ON p.id = v.package_id
	`)
	if err != nil {
		return 0, err
	}
	type item struct {
		vid, pid, raw string
		mut           bool
		created       *time.Time
		archived      bool
	}
	var items []item
	for rows.Next() {
		var it item
		if err := rows.Scan(&it.vid, &it.pid, &it.raw, &it.mut, &it.created, &it.archived); err == nil {
			items = append(items, it)
		}
	}
	rows.Close()

	updated := 0
	for _, it := range items {
		pp := parser.ParsePackage(it.raw)
		ver := model.VersionRecord{
			ParseStatus:           pp.Status,
			CapsMode:              pp.CapsMode,
			RuntimeCaps:           pp.Caps,
			TestCaps:              pp.TestCaps,
			HasFFI:                pp.FFI.Enabled,
			FFISummary:            pp.FFI,
			DocWarnings:           pp.DocWarnings,
			Grants:                pp.Grants,
			IsTagMutated:          it.mut,
			ManifestSchemaVersion: pp.SchemaVersion,
		}
		flags := trust.ComputeTrustFlags(it.created, it.archived, ver, now)
		warnJSON, _ := json.Marshal(nonNilSlice(pp.DocWarnings))
		ffiJSON, _ := json.Marshal(pp.FFI)
		flagsJSON, _ := json.Marshal(flags)
		if _, err := s.pool.Exec(ctx, `
			UPDATE versions SET
				manifest_schema_version = $2,
				parse_status = $3,
				parse_error = $4,
				doc_warnings = $5,
				caps_mode = $6,
				has_ffi = $7,
				ffi_summary = $8,
				trust_flags = $9,
				updated_at = $10
			WHERE id = $1
		`, it.vid, pp.SchemaVersion, string(pp.Status), pp.Error, warnJSON, string(pp.CapsMode), pp.FFI.Enabled, ffiJSON, flagsJSON, now); err != nil {
			return updated, err
		}
		_, _ = s.pool.Exec(ctx, `UPDATE packages SET latest_caps_mode = $2, latest_has_ffi = $3, trust_flags = $4 WHERE id = $1 AND latest_version_id = $5`,
			it.pid, string(pp.CapsMode), pp.FFI.Enabled, flagsJSON, it.vid)
		updated++
	}
	return updated, nil
}

func (s *PostgresStore) EnqueueJob(ctx context.Context, kind string, payload any, dedupeKey string, runAfter time.Time) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	var dk *string
	if dedupeKey != "" {
		dk = &dedupeKey
	}
	_, err = s.pool.Exec(ctx, `
		INSERT INTO crawl_jobs (kind, payload, dedupe_key, run_after)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (dedupe_key) WHERE dedupe_key IS NOT NULL AND status IN ('pending', 'running') DO NOTHING
	`, kind, raw, dk, runAfter)
	return err
}

func (s *PostgresStore) ClaimNextJob(ctx context.Context, workerID string) (*Job, error) {
	var j Job
	err := s.pool.QueryRow(ctx, `
		UPDATE crawl_jobs SET
			status = 'running',
			attempts = attempts + 1,
			locked_at = NOW(),
			locked_by = $1,
			updated_at = NOW()
		WHERE id = (
			SELECT id FROM crawl_jobs
			WHERE status = 'pending' AND run_after <= NOW()
			ORDER BY run_after ASC, id ASC
			FOR UPDATE SKIP LOCKED
			LIMIT 1
		)
		RETURNING id, kind, payload, attempts
	`, workerID).Scan(&j.ID, &j.Kind, &j.Payload, &j.Attempts)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &j, nil
}

func (s *PostgresStore) CompleteJob(ctx context.Context, id int64) error {
	_, err := s.pool.Exec(ctx, `UPDATE crawl_jobs SET status = 'done', updated_at = NOW() WHERE id = $1`, id)
	return err
}

func (s *PostgresStore) FailJob(ctx context.Context, id int64, errMsg string, retryAfter time.Duration) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE crawl_jobs SET
			status = CASE WHEN attempts >= max_attempts THEN 'failed' ELSE 'pending' END,
			run_after = NOW() + ($3 * INTERVAL '1 second'),
			last_error = $2,
			updated_at = NOW()
		WHERE id = $1
	`, id, errMsg, int(retryAfter.Seconds()))
	return err
}

func nonNilSlice(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
