package model

import (
	"encoding/json"
	"time"
)

type AdminSession struct {
	ID         string    `json:"id"`
	Email      string    `json:"email"`
	ExpiresAt  time.Time `json:"expires_at"`
	CreatedAt  time.Time `json:"created_at"`
	LastSeenAt time.Time `json:"last_seen_at"`
}

type AdminAuditLog struct {
	ID         int64           `json:"id"`
	AdminEmail string          `json:"admin_email"`
	Action     string          `json:"action"`
	TargetType string          `json:"target_type"`
	TargetID   string          `json:"target_id"`
	Detail     json.RawMessage `json:"detail"`
	CreatedAt  time.Time       `json:"created_at"`
}

type AdminDashboard struct {
	TotalPackages      int             `json:"total_packages"`
	HiddenPackages     int             `json:"hidden_packages"`
	PendingSubmissions int             `json:"pending_submissions"`
	IndexedToday       int             `json:"indexed_today"`
	OpenReports        int             `json:"open_reports"`
	SyncFailureCount   int             `json:"sync_failure_count"`
	ParseFailureCount  int             `json:"parse_failure_count"`
	TagMutationCount   int             `json:"tag_mutation_count"`
	RecentActivity     []AdminAuditLog `json:"recent_activity"`
}

type AdminSyncIssue struct {
	PackageID           string     `json:"package_id"`
	CanonicalCoord      string     `json:"canonical_coord"`
	ManifestName        string     `json:"manifest_name"`
	Owner               string     `json:"owner"`
	Repo                string     `json:"repo"`
	Subpath             string     `json:"subpath"`
	LastHTTPStatus      int        `json:"last_http_status"`
	ConsecutiveFailures int        `json:"consecutive_failures"`
	LastSyncStatus      string     `json:"last_sync_status"`
	LastCheckedAt       *time.Time `json:"last_checked_at,omitempty"`
	LastError           string     `json:"last_error"`
	NextSyncAt          *time.Time `json:"next_sync_at,omitempty"`
	UpdatedAt           time.Time  `json:"updated_at"`
}

type AdminSyncSummary struct {
	OK        int `json:"ok"`
	Unchanged int `json:"unchanged"`
	Error     int `json:"error"`
	Missing   int `json:"missing"`
	Pending   int `json:"pending"`
}

type AdminParseFailure struct {
	PackageID      string     `json:"package_id"`
	CanonicalCoord string     `json:"canonical_coord"`
	ManifestName   string     `json:"manifest_name"`
	LatestRef      string     `json:"latest_ref"`
	ParseError     string     `json:"parse_error"`
	LastSyncedAt   *time.Time `json:"last_synced_at,omitempty"`
}

type AdminTagMutation struct {
	ID             string    `json:"id"`
	PackageID      string    `json:"package_id"`
	CanonicalCoord string    `json:"canonical_coord"`
	ManifestName   string    `json:"manifest_name"`
	GitRef         string    `json:"git_ref"`
	PreviousSHA    string    `json:"previous_sha"`
	NewSHA         string    `json:"new_sha"`
	DetectedAt     time.Time `json:"detected_at"`
}

type AdminSyncHealth struct {
	Summary         AdminSyncSummary    `json:"summary"`
	SyncFailures    []AdminSyncIssue    `json:"sync_failures"`
	ParseFailures   []AdminParseFailure `json:"parse_failures"`
	RecentMutations []AdminTagMutation  `json:"recent_mutations"`
}

type AdminSubmission struct {
	ID             string     `json:"id"`
	RepoURL        string     `json:"repo_url"`
	CanonicalCoord string     `json:"canonical_coord"`
	Subpath        string     `json:"subpath"`
	Note           string     `json:"note"`
	SubmitterEmail string     `json:"submitter_email"`
	InternalNote   string     `json:"internal_note"`
	ReviewedBy     string     `json:"reviewed_by"`
	Status         string     `json:"status"`
	ErrorMessage   string     `json:"error_message"`
	CreatedAt      time.Time  `json:"created_at"`
	ProcessedAt    *time.Time `json:"processed_at,omitempty"`
}

type AdminPackageSummary struct {
	ID             string     `json:"id"`
	CanonicalCoord string     `json:"canonical_coord"`
	SourceHost     string     `json:"source_host"`
	Owner          string     `json:"owner"`
	Repo           string     `json:"repo"`
	Subpath        string     `json:"subpath"`
	ManifestName   string     `json:"manifest_name"`
	IsOfficial     bool       `json:"is_official"`
	IsHidden       bool       `json:"is_hidden"`
	IsArchived     bool       `json:"is_archived"`
	LatestRef      string     `json:"latest_ref"`
	LatestCapsMode CapsMode   `json:"latest_caps_mode"`
	LatestHasFFI   bool       `json:"latest_has_ffi"`
	Stars          int        `json:"stars"`
	LastSyncedAt   *time.Time `json:"last_synced_at,omitempty"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

type AdminPackageList struct {
	Items []AdminPackageSummary `json:"items"`
	Total int                   `json:"total"`
}

type AdminSyncState struct {
	ETag                string     `json:"etag"`
	LastHTTPStatus      int        `json:"last_http_status"`
	ConsecutiveFailures int        `json:"consecutive_failures"`
	LastCheckedAt       *time.Time `json:"last_checked_at,omitempty"`
	LastChangedAt       *time.Time `json:"last_changed_at,omitempty"`
	LastCommitSHA       string     `json:"last_commit_sha"`
	LastSyncStatus      string     `json:"last_sync_status"`
	NextSyncAt          *time.Time `json:"next_sync_at,omitempty"`
	LastError           string     `json:"last_error"`
	UpdatedAt           *time.Time `json:"updated_at,omitempty"`
}

type AdminPackageDetail struct {
	AdminPackageSummary
	Description     string          `json:"description"`
	RepoURL         string          `json:"repo_url"`
	HomepageURL     string          `json:"homepage_url"`
	LicenseSPDX     string          `json:"license_spdx"`
	DefaultBranch   string          `json:"default_branch"`
	DiscoverySource string          `json:"discovery_source"`
	Forks           int             `json:"forks"`
	OpenIssues      int             `json:"open_issues"`
	Topics          []string        `json:"topics"`
	RepoCreatedAt   *time.Time      `json:"repo_created_at,omitempty"`
	LastCommitAt    *time.Time      `json:"last_commit_at,omitempty"`
	CreatedAt       time.Time       `json:"created_at"`
	TrustFlags      []TrustFlag     `json:"trust_flags"`
	LatestVersion   *VersionRecord  `json:"latest_version,omitempty"`
	SyncState       *AdminSyncState `json:"sync_state,omitempty"`
	TagMutations    []TagMutation   `json:"tag_mutations"`
	AuditHistory    []AdminAuditLog `json:"audit_history"`
}

type AdminReport struct {
	ID             string     `json:"id"`
	PackageID      string     `json:"package_id"`
	CanonicalCoord string     `json:"canonical_coord"`
	SourceHost     string     `json:"source_host"`
	Owner          string     `json:"owner"`
	Repo           string     `json:"repo"`
	Subpath        string     `json:"subpath"`
	ManifestName   string     `json:"manifest_name"`
	IsHidden       bool       `json:"is_hidden"`
	VersionRef     string     `json:"version_ref"`
	CommitSHA      string     `json:"commit_sha"`
	Reason         string     `json:"reason"`
	Details        string     `json:"details"`
	Status         string     `json:"status"`
	ModeratorNote  string     `json:"moderator_note"`
	CreatedAt      time.Time  `json:"created_at"`
	ResolvedAt     *time.Time `json:"resolved_at,omitempty"`
}
