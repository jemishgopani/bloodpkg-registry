package model

import (
	"fmt"
	"strings"
	"time"
)

type CapsMode string

const (
	CapsExplicitList  CapsMode = "explicit_list"
	CapsEmpty         CapsMode = "empty_restricted"
	CapsOmitted       CapsMode = "omitted_all_local_none_fetched"
	CapsParseFailed   CapsMode = "parse_failed"
)

type ParseStatus string

const (
	ParseOK      ParseStatus = "ok"
	ParsePartial ParseStatus = "partial"
	ParseFailed  ParseStatus = "failed"
)

// CanonicalCoord builds the immutable Git-coordinate identifier used across the registry.
// Example: github:owner/repo or github:anomalyco/blood//pkg/http
func CanonicalCoord(host, owner, repo, subpath string) string {
	host = strings.ToLower(strings.TrimSpace(host))
	owner = strings.ToLower(strings.TrimSpace(owner))
	repo = strings.ToLower(strings.TrimSpace(repo))
	subpath = strings.Trim(strings.TrimSpace(subpath), "/")
	if subpath == "" {
		return fmt.Sprintf("%s:%s/%s", host, owner, repo)
	}
	return fmt.Sprintf("%s:%s/%s//%s", host, owner, repo, subpath)
}

type TrustFlag struct {
	Code     string `json:"code"`
	Severity string `json:"severity"` // info | warning | high
	Message  string `json:"message"`
}

type FFISummary struct {
	Enabled    bool     `json:"enabled"`
	Symbols    []string `json:"symbols,omitempty"`
	CSources   []string `json:"c_sources,omitempty"`
	Libs       []string `json:"libs,omitempty"`
	Frameworks []string `json:"frameworks,omitempty"`
	Platforms  []string `json:"platforms,omitempty"`
}

type Dependency struct {
	DepName     string   `json:"dep_name"`
	Scope       string   `json:"scope"`       // runtime | test
	SourceKind  string   `json:"source_kind"` // blood | git | path | workspace | unknown
	DepCoord    string   `json:"dep_coord,omitempty"`
	DepURL      string   `json:"dep_url,omitempty"`
	DepRef      string   `json:"dep_ref,omitempty"`
	DepSubpath  string   `json:"dep_subpath,omitempty"`
	CapsMode    CapsMode `json:"caps_mode"`
	GrantedCaps []string `json:"granted_caps"`
}

type Grant struct {
	Via            []string `json:"via"`
	Caps           []string `json:"caps"`
	AllowFFI       bool     `json:"allow_ffi"`
	AllowCallbacks bool     `json:"allow_callbacks"`
}

type TagMutation struct {
	ID          string    `json:"id"`
	GitRef      string    `json:"git_ref"`
	PreviousSHA string    `json:"previous_sha"`
	NewSHA      string    `json:"new_sha"`
	DetectedAt  time.Time `json:"detected_at"`
}

type PackageSummary struct {
	ID              string      `json:"id"`
	CanonicalCoord  string      `json:"canonical_coord"`
	SourceHost      string      `json:"source_host"`
	Owner           string      `json:"owner"`
	Repo            string      `json:"repo"`
	Subpath         string      `json:"subpath"`
	ManifestName    string      `json:"manifest_name"`
	Description     string      `json:"description"`
	RepoURL         string      `json:"repo_url"`
	LicenseSPDX     string      `json:"license_spdx"`
	Stars           int         `json:"stars"`
	Forks           int         `json:"forks"`
	RepoCreatedAt   *time.Time  `json:"repo_created_at,omitempty"`
	LastCommitAt    *time.Time  `json:"last_commit_at,omitempty"`
	IsArchived      bool        `json:"is_archived"`
	IsOfficial      bool        `json:"is_official"`
	LatestVersion   string      `json:"latest_version"`
	LatestRef       string      `json:"latest_ref"`
	LatestSHA       string      `json:"latest_sha"`
	LatestCapsMode  CapsMode    `json:"latest_caps_mode"`
	LatestCaps      []string    `json:"latest_caps"`
	LatestHasFFI    bool        `json:"latest_has_ffi"`
	TrustFlags      []TrustFlag `json:"trust_flags"`
	DiscoverySource string      `json:"discovery_source"`
	LastSyncedAt    *time.Time  `json:"last_synced_at,omitempty"`
}

type VersionRecord struct {
	ID                    string       `json:"id"`
	VersionLabel          string       `json:"version_label"`
	GitRef                string       `json:"git_ref"`
	ResolvedCommitSHA     string       `json:"resolved_commit_sha"`
	PublishedAt           *time.Time   `json:"published_at,omitempty"`
	EntryPoint            string       `json:"entry_point,omitempty"`
	SrcDir                string       `json:"src_dir,omitempty"`
	CompilerCompat        string       `json:"compiler_compat,omitempty"`
	ManifestSchemaVersion string       `json:"manifest_schema_version"`
	ParseStatus           ParseStatus  `json:"parse_status"`
	ParseError            string       `json:"parse_error,omitempty"`
	DocWarnings           []string     `json:"doc_warnings"`
	UnloadedGlobs         []string     `json:"unloaded_globs"`
	ManifestSHA256        string       `json:"manifest_sha256"`
	RawManifest           string       `json:"raw_manifest"`
	CapsMode              CapsMode     `json:"caps_mode"`
	RuntimeCaps           []string     `json:"runtime_caps"`
	TestCaps              []string     `json:"test_caps"`
	HasFFI                bool         `json:"has_ffi"`
	FFISummary            FFISummary   `json:"ffi_summary"`
	Dependencies          []Dependency `json:"dependencies"`
	Grants                []Grant      `json:"grants"`
	TrustFlags            []TrustFlag  `json:"trust_flags"`
	IsYanked              bool         `json:"is_yanked"`
	IsTagMutated          bool         `json:"is_tag_mutated"`
}

type PackageDetail struct {
	PackageSummary
	HomepageURL    string         `json:"homepage_url,omitempty"`
	DefaultBranch  string         `json:"default_branch"`
	OpenIssues     int            `json:"open_issues"`
	Topics         []string       `json:"topics"`
	ReadmeMarkdown string         `json:"readme_markdown"`
	ReadmePath     string         `json:"readme_path,omitempty"`
	LatestDetail   *VersionRecord `json:"latest_detail,omitempty"`
	InstallTag     string         `json:"install_tag"`
	InstallSHA     string         `json:"install_sha"`
	LastCheckedAt  *time.Time     `json:"last_checked_at,omitempty"`
	TagMutations   []TagMutation  `json:"tag_mutations"`
}

type DiffDepChange struct {
	DepName  string   `json:"dep_name"`
	Scope    string   `json:"scope"`
	FromCaps []string `json:"from_caps,omitempty"`
	ToCaps   []string `json:"to_caps,omitempty"`
	FromRef  string   `json:"from_ref,omitempty"`
	ToRef    string   `json:"to_ref,omitempty"`
}

type VersionDiff struct {
	CanonicalCoord string          `json:"canonical_coord"`
	FromRef        string          `json:"from_ref"`
	FromSHA        string          `json:"from_sha"`
	ToRef          string          `json:"to_ref"`
	ToSHA          string          `json:"to_sha"`
	FromCapsMode   CapsMode        `json:"from_caps_mode"`
	ToCapsMode     CapsMode        `json:"to_caps_mode"`
	Escalated      bool            `json:"escalated"`
	EscalationNotes []string       `json:"escalation_notes"`
	CapsAdded      []string        `json:"caps_added"`
	CapsRemoved    []string        `json:"caps_removed"`
	TestCapsAdded  []string        `json:"test_caps_added"`
	TestCapsRemoved []string       `json:"test_caps_removed"`
	FFIAdded       bool            `json:"ffi_added"`
	FFIRemoved     bool            `json:"ffi_removed"`
	FFISymbolsAdded []string       `json:"ffi_symbols_added"`
	FFILibsAdded   []string        `json:"ffi_libs_added"`
	DepsAdded      []Dependency    `json:"deps_added"`
	DepsRemoved    []Dependency    `json:"deps_removed"`
	DepsChanged    []DiffDepChange `json:"deps_changed"`
}

type DependentSummary struct {
	CanonicalCoord string   `json:"canonical_coord"`
	ManifestName   string   `json:"manifest_name"`
	Owner          string   `json:"owner"`
	Repo           string   `json:"repo"`
	Subpath        string   `json:"subpath"`
	DepScope       string   `json:"dep_scope"`
	GrantedCaps    []string `json:"granted_caps"`
	IsOfficial     bool     `json:"is_official"`
	Stars          int      `json:"stars"`
}

type Stats struct {
	TotalPackages    int        `json:"total_packages"`
	OfficialPackages int        `json:"official_packages"`
	PurePackages     int        `json:"pure_packages"`
	FFIPackages      int        `json:"ffi_packages"`
	OmittedCapsCount int        `json:"omitted_caps_count"`
	TotalVersions    int        `json:"total_versions"`
	TagMutations     int        `json:"tag_mutations"`
	OpenReports      int        `json:"open_reports"`
	LastSyncedAt     *time.Time `json:"last_synced_at,omitempty"`
}

type IndexEntry struct {
	Coord    string   `json:"coord"`
	Name     string   `json:"name"`
	Version  string   `json:"version"`
	Ref      string   `json:"ref"`
	SHA      string   `json:"sha"`
	CapsMode CapsMode `json:"caps_mode"`
	Caps     []string `json:"caps"`
	HasFFI   bool     `json:"has_ffi"`
	Official bool     `json:"official"`
	Stars    int      `json:"stars"`
}

type TagMutationFeedItem struct {
	ID             string    `json:"id"`
	CanonicalCoord string    `json:"canonical_coord"`
	SourceHost     string    `json:"source_host"`
	Owner          string    `json:"owner"`
	Repo           string    `json:"repo"`
	Subpath        string    `json:"subpath"`
	ManifestName   string    `json:"manifest_name"`
	GitRef         string    `json:"git_ref"`
	PreviousSHA    string    `json:"previous_sha"`
	NewSHA         string    `json:"new_sha"`
	DetectedAt     time.Time `json:"detected_at"`
}

type SearchParams struct {
	Query    string
	Cap      string
	CapsMode string
	Official *bool
	FFI      *bool
	License  string
	Sort     string // relevance | stars | updated | newest | name
	Limit    int
	Offset   int
}

type SearchResult struct {
	Items      []PackageSummary `json:"items"`
	Total      int              `json:"total"`
	NextCursor string           `json:"next_cursor,omitempty"`
}

type Submission struct {
	ID             string    `json:"id"`
	RepoURL        string    `json:"repo_url"`
	CanonicalCoord string    `json:"canonical_coord"`
	Subpath        string    `json:"subpath"`
	Note           string    `json:"note"`
	SubmitterEmail string    `json:"-"`
	SubmitterHash  string    `json:"-"`
	EmailQueued    bool      `json:"email_queued"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
}

type Report struct {
	ID             string    `json:"id"`
	PackageID      string    `json:"package_id"`
	CanonicalCoord string    `json:"canonical_coord"`
	VersionRef     string    `json:"version_ref"`
	CommitSHA      string    `json:"commit_sha"`
	Reason         string    `json:"reason"`
	Details        string    `json:"details"`
	ReporterHash   string    `json:"-"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
}

type PackageSnapshot struct {
	CanonicalCoord  string
	SourceHost      string
	Owner           string
	Repo            string
	Subpath         string
	ManifestName    string
	Description     string
	RepoURL         string
	HomepageURL     string
	LicenseSPDX     string
	DefaultBranch   string
	Topics          []string
	Stars           int
	Forks           int
	OpenIssues      int
	RepoCreatedAt   *time.Time
	LastCommitAt    *time.Time
	IsArchived      bool
	IsOfficial      bool
	DiscoverySource string
	ReadmeMarkdown  string
	ReadmePath      string
	Version         VersionRecord
	ETag            string
	HTTPStatus      int
}
