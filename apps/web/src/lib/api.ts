export type CapsMode =
  | "explicit_list"
  | "empty_restricted"
  | "omitted_all_local_none_fetched"
  | "parse_failed";

export interface TrustFlag {
  code: string;
  severity: "info" | "warning" | "high";
  message: string;
}

export interface FFISummary {
  enabled: boolean;
  symbols?: string[];
  c_sources?: string[];
  libs?: string[];
  frameworks?: string[];
  platforms?: string[];
}

export interface Dependency {
  dep_name: string;
  scope: "runtime" | "test";
  source_kind: "blood" | "git" | "path" | "workspace" | "unknown";
  dep_coord?: string;
  dep_url?: string;
  dep_ref?: string;
  dep_subpath?: string;
  caps_mode: CapsMode;
  granted_caps: string[];
}

export interface Grant {
  via: string[];
  caps: string[];
  allow_ffi: boolean;
  allow_callbacks: boolean;
}

export interface TagMutation {
  id: string;
  git_ref: string;
  previous_sha: string;
  new_sha: string;
  detected_at: string;
}

export interface PackageSummary {
  id: string;
  canonical_coord: string;
  source_host: string;
  owner: string;
  repo: string;
  subpath: string;
  manifest_name: string;
  description: string;
  repo_url: string;
  license_spdx: string;
  stars: number;
  forks: number;
  repo_created_at?: string;
  last_commit_at?: string;
  is_archived: boolean;
  is_official: boolean;
  latest_version: string;
  latest_ref: string;
  latest_sha: string;
  latest_caps_mode: CapsMode;
  latest_caps: string[];
  latest_has_ffi: boolean;
  trust_flags: TrustFlag[];
  discovery_source: string;
  last_synced_at?: string;
}

export interface VersionRecord {
  id: string;
  version_label: string;
  git_ref: string;
  resolved_commit_sha: string;
  published_at?: string;
  entry_point?: string;
  src_dir?: string;
  compiler_compat?: string;
  manifest_schema_version: string;
  parse_status: "ok" | "partial" | "failed";
  parse_error?: string;
  doc_warnings: string[];
  unloaded_globs: string[];
  manifest_sha256: string;
  raw_manifest: string;
  caps_mode: CapsMode;
  runtime_caps: string[];
  test_caps: string[];
  has_ffi: boolean;
  ffi_summary: FFISummary;
  dependencies: Dependency[];
  grants: Grant[];
  trust_flags: TrustFlag[];
  is_yanked: boolean;
  is_tag_mutated: boolean;
}

export interface PackageDetail extends PackageSummary {
  homepage_url?: string;
  default_branch: string;
  open_issues: number;
  topics: string[];
  readme_markdown: string;
  readme_path?: string;
  latest_detail?: VersionRecord;
  install_tag: string;
  install_sha: string;
  last_checked_at?: string;
  tag_mutations: TagMutation[];
}

export interface VersionDiff {
  canonical_coord: string;
  from_ref: string;
  from_sha: string;
  to_ref: string;
  to_sha: string;
  from_caps_mode: CapsMode;
  to_caps_mode: CapsMode;
  escalated: boolean;
  escalation_notes: string[];
  caps_added: string[];
  caps_removed: string[];
  test_caps_added: string[];
  test_caps_removed: string[];
  ffi_added: boolean;
  ffi_removed: boolean;
  ffi_symbols_added: string[];
  ffi_libs_added: string[];
  deps_added: Dependency[];
  deps_removed: Dependency[];
  deps_changed: Array<{
    dep_name: string;
    scope: string;
    from_caps?: string[];
    to_caps?: string[];
    from_ref?: string;
    to_ref?: string;
  }>;
}

export interface DependentSummary {
  canonical_coord: string;
  manifest_name: string;
  owner: string;
  repo: string;
  subpath: string;
  dep_scope: string;
  granted_caps: string[];
  is_official: boolean;
  stars: number;
}

export interface Stats {
  total_packages: number;
  official_packages: number;
  pure_packages: number;
  ffi_packages: number;
  omitted_caps_count: number;
  total_versions: number;
  tag_mutations: number;
  open_reports: number;
  last_synced_at?: string;
}

export interface SearchResult {
  items: PackageSummary[];
  total: number;
  next_cursor?: string;
}

export interface IndexEntry {
  coord: string;
  name: string;
  version: string;
  ref: string;
  sha: string;
  caps_mode: CapsMode;
  caps: string[];
  has_ffi: boolean;
  official: boolean;
  stars: number;
}

export interface IndexSnapshot {
  generated_at?: string;
  schema: string;
  packages: IndexEntry[];
}

export interface MutationFeedItem {
  id: string;
  canonical_coord: string;
  source_host: string;
  owner: string;
  repo: string;
  subpath: string;
  manifest_name: string;
  git_ref: string;
  previous_sha: string;
  new_sha: string;
  detected_at: string;
}

export function getServerAPIBase(): string {
  return (process.env.BLOODPKG_API_URL || process.env.NEXT_PUBLIC_API_URL || "").replace(/\/+$/, "");
}

export function getClientAPIBase(): string {
  // Empty string uses same-origin Next.js /v1/* proxy routes so no localhost URLs leak into HTML/JS.
  return "";
}

export function packageHref(pkg: Pick<PackageSummary, "source_host" | "owner" | "repo" | "subpath">): string {
  const base = `/p/${encodeURIComponent(pkg.source_host)}/${encodeURIComponent(pkg.owner)}/${encodeURIComponent(pkg.repo)}`;
  if (!pkg.subpath) return base;
  return `${base}?subpath=${encodeURIComponent(pkg.subpath)}`;
}

const COORD_RE = /^([a-z0-9.-]+):([^/]+)\/([^/]+?)(?:\/\/(.+))?$/;

export function coordToPackageHref(coord: string): string | null {
  const match = COORD_RE.exec(coord.trim());
  if (!match) return null;
  const [, source_host, owner, repo, subpath = ""] = match;
  return packageHref({ source_host, owner, repo, subpath });
}

async function fetchJSON<T>(url: string, revalidate = 60): Promise<T | null> {
  try {
    const res = await fetch(url, { next: { revalidate } });
    if (res.status === 404) return null;
    if (!res.ok) return null;
    return (await res.json()) as T;
  } catch {
    return null;
  }
}

export async function fetchStats(): Promise<Stats | null> {
  return fetchJSON<Stats>(`${getServerAPIBase()}/v1/stats`, 60);
}

export async function fetchIndexSnapshot(): Promise<IndexSnapshot | null> {
  return fetchJSON<IndexSnapshot>(`${getServerAPIBase()}/v1/index.json`, 3600);
}

export async function fetchRecentMutations(limit = 50): Promise<MutationFeedItem[]> {
  const data = await fetchJSON<{ mutations: MutationFeedItem[] }>(
    `${getServerAPIBase()}/v1/mutations?limit=${limit}`,
    300,
  );
  return data?.mutations ?? [];
}

export async function fetchPackages(query: Record<string, string | undefined>): Promise<SearchResult | null> {
  const sp = new URLSearchParams();
  for (const [k, v] of Object.entries(query)) {
    if (v && v.trim() !== "") sp.set(k, v.trim());
  }
  return fetchJSON<SearchResult>(`${getServerAPIBase()}/v1/packages?${sp.toString()}`, 30);
}

export async function fetchPackageDetail(
  host: string,
  owner: string,
  repo: string,
  subpath?: string,
): Promise<PackageDetail | null> {
  const q = subpath ? `?subpath=${encodeURIComponent(subpath)}` : "";
  return fetchJSON<PackageDetail>(
    `${getServerAPIBase()}/v1/packages/${encodeURIComponent(host)}/${encodeURIComponent(owner)}/${encodeURIComponent(repo)}${q}`,
    60,
  );
}

export async function fetchVersions(
  host: string,
  owner: string,
  repo: string,
  subpath?: string,
): Promise<{ versions: VersionRecord[]; tag_mutations: TagMutation[] } | null> {
  const q = subpath ? `?subpath=${encodeURIComponent(subpath)}` : "";
  return fetchJSON(
    `${getServerAPIBase()}/v1/packages/${encodeURIComponent(host)}/${encodeURIComponent(owner)}/${encodeURIComponent(repo)}/versions${q}`,
    60,
  );
}

export async function fetchDependents(
  host: string,
  owner: string,
  repo: string,
  subpath?: string,
): Promise<{ dependents: DependentSummary[] } | null> {
  const q = subpath ? `?subpath=${encodeURIComponent(subpath)}` : "";
  return fetchJSON(
    `${getServerAPIBase()}/v1/packages/${encodeURIComponent(host)}/${encodeURIComponent(owner)}/${encodeURIComponent(repo)}/dependents${q}`,
    60,
  );
}

export function formatRelativeDate(iso?: string): string {
  if (!iso) return "—";
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return "—";
  const diffDays = Math.floor((Date.now() - d.getTime()) / (1000 * 60 * 60 * 24));
  if (diffDays <= 0) return "today";
  if (diffDays === 1) return "1d ago";
  if (diffDays < 30) return `${diffDays}d ago`;
  const months = Math.floor(diffDays / 30);
  if (months < 12) return `${months}mo ago`;
  return `${Math.floor(months / 12)}y ago`;
}

export function capsModeLabel(mode: CapsMode): string {
  switch (mode) {
    case "empty_restricted":
      return "caps: [] (none)";
    case "explicit_list":
      return "Explicit caps";
    case "omitted_all_local_none_fetched":
      return "caps omitted";
    case "parse_failed":
      return "Parse failed";
  }
}

export function safeExternalHref(raw?: string): string | null {
  if (!raw) return null;
  try {
    const u = new URL(raw);
    if (u.protocol === "https:" || u.protocol === "http:" || u.protocol === "mailto:") {
      return u.toString();
    }
    return null;
  } catch {
    return null;
  }
}
