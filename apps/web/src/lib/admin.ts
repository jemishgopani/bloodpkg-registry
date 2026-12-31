import { cookies } from "next/headers";
import { redirect } from "next/navigation";
import { getServerAPIBase, type CapsMode, type TagMutation, type TrustFlag, type VersionRecord } from "./api";

export const ADMIN_COOKIE_NAME = "bloodpkg_admin_session";

export interface AdminSessionInfo {
  email: string;
  expires_at: string;
}

export interface AdminAuditLog {
  id: number;
  admin_email: string;
  action: string;
  target_type: string;
  target_id: string;
  detail: Record<string, unknown>;
  created_at: string;
}

export interface AdminDashboard {
  total_packages: number;
  hidden_packages: number;
  pending_submissions: number;
  indexed_today: number;
  open_reports: number;
  sync_failure_count: number;
  parse_failure_count: number;
  tag_mutation_count: number;
  recent_activity: AdminAuditLog[];
}

export interface AdminSyncIssue {
  package_id: string;
  canonical_coord: string;
  manifest_name: string;
  owner: string;
  repo: string;
  subpath: string;
  last_http_status: number;
  consecutive_failures: number;
  last_sync_status: string;
  last_checked_at?: string;
  last_error: string;
  next_sync_at?: string;
  updated_at: string;
}

export interface AdminSyncSummary {
  ok: number;
  unchanged: number;
  error: number;
  missing: number;
  pending: number;
}

export interface AdminParseFailure {
  package_id: string;
  canonical_coord: string;
  manifest_name: string;
  latest_ref: string;
  parse_error: string;
  last_synced_at?: string;
}

export interface AdminTagMutation {
  id: string;
  package_id: string;
  canonical_coord: string;
  manifest_name: string;
  git_ref: string;
  previous_sha: string;
  new_sha: string;
  detected_at: string;
}

export interface AdminSyncHealth {
  summary: AdminSyncSummary;
  sync_failures: AdminSyncIssue[];
  parse_failures: AdminParseFailure[];
  recent_mutations: AdminTagMutation[];
}

export interface AdminSubmission {
  id: string;
  repo_url: string;
  canonical_coord: string;
  subpath: string;
  note: string;
  submitter_email: string;
  internal_note: string;
  reviewed_by: string;
  status: string;
  error_message: string;
  created_at: string;
  processed_at?: string;
}

export interface AdminPackageSummary {
  id: string;
  canonical_coord: string;
  source_host: string;
  owner: string;
  repo: string;
  subpath: string;
  manifest_name: string;
  is_official: boolean;
  is_hidden: boolean;
  is_archived: boolean;
  latest_ref: string;
  latest_caps_mode: CapsMode;
  latest_has_ffi: boolean;
  stars: number;
  last_synced_at?: string;
  updated_at: string;
}

export interface AdminPackageList {
  items: AdminPackageSummary[];
  total: number;
}

export interface AdminPackageDetail extends AdminPackageSummary {
  description: string;
  repo_url: string;
  homepage_url: string;
  license_spdx: string;
  default_branch: string;
  discovery_source: string;
  forks: number;
  open_issues: number;
  topics: string[];
  repo_created_at?: string;
  last_commit_at?: string;
  created_at: string;
  trust_flags: TrustFlag[];
  latest_version?: VersionRecord;
  sync_state?: {
    etag: string;
    last_http_status: number;
    consecutive_failures: number;
    last_checked_at?: string;
    last_changed_at?: string;
    last_commit_sha: string;
    last_sync_status: string;
    next_sync_at?: string;
    last_error: string;
    updated_at?: string;
  };
  tag_mutations: TagMutation[];
  audit_history: AdminAuditLog[];
}

export interface AdminReport {
  id: string;
  package_id: string;
  canonical_coord: string;
  source_host: string;
  owner: string;
  repo: string;
  subpath: string;
  manifest_name: string;
  is_hidden: boolean;
  version_ref: string;
  commit_sha: string;
  reason: string;
  details: string;
  status: string;
  moderator_note: string;
  created_at: string;
  resolved_at?: string;
}

export async function getAdminCookieToken(): Promise<string | null> {
  const store = await cookies();
  return store.get(ADMIN_COOKIE_NAME)?.value ?? null;
}

export async function fetchAdminServer<T>(path: string): Promise<T | null> {
  const token = await getAdminCookieToken();
  if (!token) return null;
  try {
    const res = await fetch(`${getServerAPIBase()}${path}`, {
      headers: { Authorization: `Bearer ${token}`, Accept: "application/json" },
      cache: "no-store",
    });
    if (!res.ok) return null;
    return (await res.json()) as T;
  } catch {
    return null;
  }
}

export async function requireAdminSession(): Promise<AdminSessionInfo> {
  const sess = await fetchAdminServer<AdminSessionInfo>("/v1/admin/me");
  if (!sess) {
    redirect("/admin/login");
  }
  return sess;
}
