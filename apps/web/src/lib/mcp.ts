import { buildCapsSummaryText, SITE_URL } from "./seo";

export const MCP_SERVER_NAME = "bloodpkg";
export const MCP_SERVER_VERSION = "0.1.0";
export const DEFAULT_PROTOCOL_VERSION = "2025-03-26";
export const SUPPORTED_PROTOCOL_VERSIONS = new Set([
  "2024-11-05",
  "2025-03-26",
  "2025-06-18",
]);

const REQUEST_TIMEOUT_MS = 10_000;
const MAX_RATE_KEYS = 5_000;

interface RateBucket {
  count: number;
  resetAt: number;
}

const rateBuckets = new Map<string, RateBucket>();

function getRateLimitPerMin(): number {
  const parsed = Number.parseInt(process.env.MCP_RATE_LIMIT_PER_MIN || "60", 10);
  if (!Number.isFinite(parsed) || parsed < 1) return 60;
  return Math.min(600, parsed);
}

/**
 * Lightweight per-isolate sliding/fixed-window rate limiter.
 * On Cloudflare Workers, pair with a WAF Rate Limiting rule on /mcp for global enforcement.
 */
export function checkMcpRateLimit(clientKey: string, now = Date.now()): {
  allowed: boolean;
  remaining: number;
  resetSeconds: number;
} {
  const limit = getRateLimitPerMin();
  const windowMs = 60_000;
  if (rateBuckets.size >= MAX_RATE_KEYS) {
    for (const [k, v] of rateBuckets) {
      if (v.resetAt <= now) rateBuckets.delete(k);
    }
    if (rateBuckets.size >= MAX_RATE_KEYS) {
      rateBuckets.clear();
    }
  }
  const key = clientKey || "anon";
  const existing = rateBuckets.get(key);
  if (!existing || existing.resetAt <= now) {
    rateBuckets.set(key, { count: 1, resetAt: now + windowMs });
    return { allowed: true, remaining: limit - 1, resetSeconds: 60 };
  }
  if (existing.count >= limit) {
    return {
      allowed: false,
      remaining: 0,
      resetSeconds: Math.max(1, Math.ceil((existing.resetAt - now) / 1000)),
    };
  }
  existing.count += 1;
  return {
    allowed: true,
    remaining: Math.max(0, limit - existing.count),
    resetSeconds: Math.max(1, Math.ceil((existing.resetAt - now) / 1000)),
  };
}

export function hashClientKey(raw: string): string {
  // Simple non-cryptographic FNV-1a hex bucket key so raw IP addresses are never stored or logged.
  let h = 2166136261;
  for (let i = 0; i < raw.length; i += 1) {
    h ^= raw.charCodeAt(i);
    h = Math.imul(h, 16777619);
  }
  return `k_${(h >>> 0).toString(16)}`;
}

export function getMcpAPIBase(): string {
  const raw = (
    process.env.BLOODPKG_API_URL ||
    process.env.NEXT_PUBLIC_API_URL ||
    "https://api.bloodpkg.com"
  ).trim();
  const normalized = raw.replace(/\/+$/, "");
  try {
    const u = new URL(normalized);
    if (u.protocol === "https:" || u.protocol === "http:") {
      return u.toString().replace(/\/+$/, "");
    }
  } catch {
    // Fall back to canonical production API URL if misconfigured.
  }
  return "https://api.bloodpkg.com";
}

export function getMcpSiteBase(): string {
  return SITE_URL;
}

const COORD_RE = /^([a-z0-9.-]+):([^/\s]+)\/([^/\s]+?)(?:\/\/(.+))?$/;
const GH_URL_RE =
  /^https?:\/\/(?:www\.)?github\.com\/([^/\s]+)\/([^/\s?#]+?)(?:\.git)?(?:\/(?:tree|blob)\/[^/]+\/(.+?))?\/?(?:[?#].*)?$/i;

export function parsePackageTarget(raw: string): {
  host: string;
  owner: string;
  repo: string;
  subpath: string;
} | null {
  const s = raw.trim();
  const cm = COORD_RE.exec(s);
  if (cm) {
    return {
      host: cm[1].toLowerCase(),
      owner: cm[2].toLowerCase(),
      repo: cm[3].toLowerCase(),
      subpath: (cm[4] || "").replace(/^\/+|\/+$/g, ""),
    };
  }
  const gm = GH_URL_RE.exec(s);
  if (gm) {
    return {
      host: "github",
      owner: gm[1].toLowerCase(),
      repo: gm[2].toLowerCase(),
      subpath: (gm[3] || "").replace(/^\/+|\/+$/g, ""),
    };
  }
  return null;
}

function pkgPageURL(siteBase: string, pkg: {
  source_host: string;
  owner: string;
  repo: string;
  subpath?: string;
}): string {
  const base = `${siteBase}/p/${encodeURIComponent(pkg.source_host)}/${encodeURIComponent(pkg.owner)}/${encodeURIComponent(pkg.repo)}`;
  if (!pkg.subpath) return base;
  return `${base}?subpath=${encodeURIComponent(pkg.subpath)}`;
}

function clampLimit(raw: unknown, fallback = 10): number {
  const n = Number(raw);
  if (!Number.isFinite(n)) return fallback;
  return Math.max(1, Math.min(50, Math.floor(n)));
}

interface RawPackage {
  canonical_coord: string;
  source_host: string;
  owner: string;
  repo: string;
  subpath?: string;
  manifest_name: string;
  description?: string;
  repo_url?: string;
  license_spdx?: string;
  stars?: number;
  last_commit_at?: string;
  is_official?: boolean;
  is_archived?: boolean;
  latest_ref?: string;
  latest_sha?: string;
  latest_caps_mode: "explicit_list" | "empty_restricted" | "omitted_all_local_none_fetched" | "parse_failed";
  latest_caps?: string[];
  latest_has_ffi?: boolean;
  install_sha?: string;
  install_tag?: string;
  trust_flags?: Array<{ code: string; severity: string; message: string }>;
  tag_mutations?: Array<{ git_ref: string; previous_sha: string; new_sha: string; detected_at: string }>;
  latest_detail?: {
    test_caps?: string[];
    ffi_summary?: Record<string, unknown>;
  };
}

function summarizePackage(pkg: RawPackage, siteBase: string) {
  const caps = Array.isArray(pkg.latest_caps) ? pkg.latest_caps : [];
  const hasFFI = Boolean(pkg.latest_has_ffi);
  return {
    name: pkg.manifest_name,
    coordinate: pkg.canonical_coord,
    description: (pkg.description || "").replace(/`([^`]+)`/g, "$1"),
    caps_summary: buildCapsSummaryText(pkg.latest_caps_mode, caps, hasFFI),
    caps_mode: pkg.latest_caps_mode,
    caps,
    has_ffi: hasFFI,
    official: Boolean(pkg.is_official),
    latest_ref: pkg.latest_ref || "",
    commit_sha: pkg.latest_sha || "",
    page_url: pkgPageURL(siteBase, pkg),
  };
}

async function apiGet<T>(url: string, timeoutMs = REQUEST_TIMEOUT_MS): Promise<{
  notFound: boolean;
  data: T | null;
}> {
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), timeoutMs);
  try {
    const res = await fetch(url, {
      method: "GET",
      headers: {
        Accept: "application/json",
        "User-Agent": `bloodpkg-hosted-mcp/${MCP_SERVER_VERSION}`,
      },
      signal: controller.signal,
      cache: "no-store",
    });
    if (res.status === 404) {
      return { notFound: true, data: null };
    }
    if (!res.ok) {
      throw new Error(`bloodpkg index returned HTTP ${res.status}. Try again shortly.`);
    }
    return { notFound: false, data: (await res.json()) as T };
  } catch (err) {
    if (err instanceof Error && err.name === "AbortError") {
      throw new Error("bloodpkg index request timed out. Try again shortly.");
    }
    if (err instanceof Error && err.message.startsWith("bloodpkg index")) {
      throw err;
    }
    throw new Error("bloodpkg index is temporarily unavailable. Try again shortly.");
  } finally {
    clearTimeout(timer);
  }
}

async function resolvePackage(target: unknown, apiBase: string): Promise<RawPackage> {
  const trimmed = typeof target === "string" ? target.trim() : "";
  if (!trimmed) {
    throw new Error("Provide a package coordinate (e.g. github:anomalyco/blood//pkg/abi) or package name.");
  }

  const parsed = parsePackageTarget(trimmed);
  if (parsed) {
    const sp = parsed.subpath ? `?subpath=${encodeURIComponent(parsed.subpath)}` : "";
    const url = `${apiBase}/v1/packages/${encodeURIComponent(parsed.host)}/${encodeURIComponent(parsed.owner)}/${encodeURIComponent(parsed.repo)}${sp}`;
    const res = await apiGet<RawPackage>(url);
    if (res.notFound || !res.data) {
      throw new Error(`Package not found in bloodpkg index: ${trimmed}`);
    }
    return res.data;
  }

  const searchURL = `${apiBase}/v1/packages?q=${encodeURIComponent(trimmed)}&sort=relevance&limit=10`;
  const searchRes = await apiGet<{ items?: RawPackage[] }>(searchURL);
  const items = searchRes.data?.items || [];
  if (items.length === 0) {
    throw new Error(`No indexed Blood package matched "${trimmed}". Try a canonical coordinate like github:owner/repo.`);
  }
  const lower = trimmed.toLowerCase();
  const exact = items.filter((it) => it.manifest_name.toLowerCase() === lower);
  const chosen =
    exact.length === 1 ? exact[0] : exact.length === 0 && items.length === 1 ? items[0] : null;
  if (!chosen) {
    const list = (exact.length > 1 ? exact : items)
      .slice(0, 6)
      .map((it) => `${it.canonical_coord} (${it.manifest_name})`)
      .join(", ");
    throw new Error(`Multiple packages matched "${trimmed}". Specify a canonical coordinate: ${list}`);
  }
  const sp = chosen.subpath ? `?subpath=${encodeURIComponent(chosen.subpath)}` : "";
  const detURL = `${apiBase}/v1/packages/${encodeURIComponent(chosen.source_host)}/${encodeURIComponent(chosen.owner)}/${encodeURIComponent(chosen.repo)}${sp}`;
  const detRes = await apiGet<RawPackage>(detURL);
  if (detRes.notFound || !detRes.data) {
    throw new Error(`Matched ${chosen.canonical_coord}, but details could not be loaded right now.`);
  }
  return detRes.data;
}

export const MCP_TOOLS = [
  {
    name: "search_packages",
    description:
      "[Experimental, read-only, unofficial index] Search Blood packages by query with optional filters (official, ffi, caps_mode, cap, limit). Returns name, coordinate, description, caps summary, FFI flag, and latest ref.",
    inputSchema: {
      type: "object",
      properties: {
        query: { type: "string", description: "Search term matching package name, description, owner, repo, or coordinate." },
        official: { type: "boolean", description: "Filter to official anomalyco/blood packages (true) or community packages (false)." },
        ffi: { type: "boolean", description: "Filter by native FFI usage (true = uses ffi, false = no ffi)." },
        caps_mode: {
          type: "string",
          enum: ["empty_restricted", "explicit_list", "omitted_all_local_none_fetched", "parse_failed"],
          description: "Filter by declared caps mode.",
        },
        cap: { type: "string", description: "Optional runtime capability filter (e.g. Fs, Net, Clock, Env, Stdio, Process, Random, Db, Scheduler, Tty)." },
        limit: { type: "integer", minimum: 1, maximum: 50, default: 10, description: "Max results (1-50)." },
      },
      additionalProperties: false,
    },
    annotations: { readOnlyHint: true, destructiveHint: false, idempotentHint: true, openWorldHint: true },
  },
  {
    name: "get_package",
    description:
      "[Experimental, read-only, unofficial index] Get full public metadata and provenance for a Blood package by canonical coordinate (github:owner/repo or github:owner/repo//subpath), GitHub URL, or unambiguous package name.",
    inputSchema: {
      type: "object",
      properties: {
        target: { type: "string", description: "Package coordinate, GitHub URL, or unambiguous package name." },
      },
      required: ["target"],
      additionalProperties: false,
    },
    annotations: { readOnlyHint: true, destructiveHint: false, idempotentHint: true, openWorldHint: true },
  },
  {
    name: "get_install_command",
    description:
      "[Experimental, read-only, unofficial index] Return a SHA-pinned `blood pkg add` install command when a 40-char commit SHA is available, or clearly indicate a mutable tag/branch fallback. Always advise reviewing source, caps, and FFI before installing.",
    inputSchema: {
      type: "object",
      properties: {
        target: { type: "string", description: "Package coordinate, GitHub URL, or unambiguous package name." },
      },
      required: ["target"],
      additionalProperties: false,
    },
    annotations: { readOnlyHint: true, destructiveHint: false, idempotentHint: true, openWorldHint: true },
  },
  {
    name: "list_recent",
    description:
      "[Experimental, read-only, unofficial index] List recently updated or newly indexed Blood packages with caps summary, FFI flag, latest ref, and commit SHA.",
    inputSchema: {
      type: "object",
      properties: {
        mode: {
          type: "string",
          enum: ["updated", "newest"],
          default: "updated",
          description: "'updated' sorts by last commit time; 'newest' sorts by repository creation date.",
        },
        limit: { type: "integer", minimum: 1, maximum: 50, default: 10, description: "Max results (1-50)." },
      },
      additionalProperties: false,
    },
    annotations: { readOnlyHint: true, destructiveHint: false, idempotentHint: true, openWorldHint: true },
  },
] as const;

export async function callMcpTool(
  name: unknown,
  rawArgs: unknown,
  apiBase = getMcpAPIBase(),
  siteBase = getMcpSiteBase(),
): Promise<unknown> {
  const args = rawArgs && typeof rawArgs === "object" && !Array.isArray(rawArgs)
    ? (rawArgs as Record<string, unknown>)
    : {};

  switch (name) {
    case "search_packages": {
      const sp = new URLSearchParams();
      if (typeof args.query === "string" && args.query.trim()) sp.set("q", args.query.trim());
      if (typeof args.official === "boolean") sp.set("official", String(args.official));
      if (typeof args.ffi === "boolean") sp.set("ffi", String(args.ffi));
      if (typeof args.caps_mode === "string" && args.caps_mode.trim()) sp.set("caps_mode", args.caps_mode.trim());
      if (typeof args.cap === "string" && args.cap.trim()) sp.set("cap", args.cap.trim().replace(/^\./, ""));
      sp.set("limit", String(clampLimit(args.limit, 10)));
      sp.set("sort", sp.has("q") ? "relevance" : "stars");

      const res = await apiGet<{ total?: number; items?: RawPackage[] }>(
        `${apiBase}/v1/packages?${sp.toString()}`,
      );
      const items = res.data?.items || [];
      return {
        experimental: true,
        total: res.data?.total ?? 0,
        items: items.map((pkg) => summarizePackage(pkg, siteBase)),
        note: "Unofficial, experimental, index-only registry. Review source, caps, native FFI, and commit SHA before installing.",
      };
    }

    case "get_package": {
      const pkg = await resolvePackage(args.target, apiBase);
      const caps = Array.isArray(pkg.latest_caps) ? pkg.latest_caps : [];
      const hasFFI = Boolean(pkg.latest_has_ffi);
      const mutations = Array.isArray(pkg.tag_mutations) ? pkg.tag_mutations : [];
      return {
        experimental: true,
        name: pkg.manifest_name,
        coordinate: pkg.canonical_coord,
        description: (pkg.description || "").replace(/`([^`]+)`/g, "$1"),
        repo_url: pkg.repo_url || "",
        subpath: pkg.subpath || "",
        page_url: pkgPageURL(siteBase, pkg),
        official: Boolean(pkg.is_official),
        archived: Boolean(pkg.is_archived),
        caps_mode: pkg.latest_caps_mode,
        caps,
        test_caps: pkg.latest_detail?.test_caps || [],
        caps_summary: buildCapsSummaryText(pkg.latest_caps_mode, caps, hasFFI),
        has_ffi: hasFFI,
        ffi_summary: pkg.latest_detail?.ffi_summary || { enabled: hasFFI },
        latest_ref: pkg.latest_ref || "",
        commit_sha: pkg.latest_sha || "",
        license: pkg.license_spdx || "",
        updated_at: pkg.last_commit_at || null,
        stars: pkg.stars ?? 0,
        tag_mutations_count: mutations.length,
        trust_flags: (pkg.trust_flags || []).map((f) => f.code),
        review_note: "Automatically indexed from public Git without executing code. Review source and package.blood before use.",
      };
    }

    case "get_install_command": {
      const pkg = await resolvePackage(args.target, apiBase);
      const hasSHA = typeof pkg.latest_sha === "string" && /^[0-9a-f]{40}$/i.test(pkg.latest_sha);
      const pinned = Boolean(hasSHA && pkg.install_sha);
      const command = pinned ? pkg.install_sha! : pkg.install_tag || "";
      if (!command) {
        throw new Error(`No install command is available for ${pkg.canonical_coord}. Inspect ${pkg.repo_url || "the source repository"} directly.`);
      }
      const mutations = Array.isArray(pkg.tag_mutations) ? pkg.tag_mutations : [];
      const warnings: string[] = [];
      if (!pinned) {
        warnings.push("No 40-char commit SHA is available; returning the best available mutable tag/branch command.");
      }
      if (pkg.latest_caps_mode === "omitted_all_local_none_fetched") {
        warnings.push("caps field is omitted (allows all host capabilities locally, none when fetched).");
      }
      if (pkg.latest_has_ffi) {
        warnings.push("Package declares native FFI code outside Blood's capability sandbox.");
      }
      if (mutations.length > 0) {
        warnings.push(`Tag mutation history recorded (${mutations.length} event${mutations.length === 1 ? "" : "s"}).`);
      }
      return {
        experimental: true,
        name: pkg.manifest_name,
        coordinate: pkg.canonical_coord,
        command,
        pinned,
        latest_ref: pkg.latest_ref || "",
        commit_sha: pkg.latest_sha || "",
        page_url: pkgPageURL(siteBase, pkg),
        warnings,
        review_note: "Review source code, package.blood, caps, and native FFI before running this command.",
      };
    }

    case "list_recent": {
      const mode = args.mode === "newest" ? "newest" : "updated";
      const limit = clampLimit(args.limit, 10);
      const res = await apiGet<{ total?: number; items?: RawPackage[] }>(
        `${apiBase}/v1/packages?sort=${mode}&limit=${limit}`,
      );
      const items = res.data?.items || [];
      return {
        experimental: true,
        mode,
        total_indexed: res.data?.total ?? 0,
        items: items.map((pkg) => summarizePackage(pkg, siteBase)),
      };
    }

    default:
      throw new Error(`Unknown tool: ${String(name)}`);
  }
}

export interface JsonRpcRequest {
  jsonrpc?: string;
  id?: string | number | null;
  method?: string;
  params?: Record<string, unknown>;
}

export interface JsonRpcResponse {
  jsonrpc: "2.0";
  id: string | number | null;
  result?: unknown;
  error?: { code: number; message: string };
}

export async function handleMcpRpc(msg: JsonRpcRequest): Promise<{
  response: JsonRpcResponse | null;
  protocolVersion?: string;
  event: string;
  isError: boolean;
}> {
  if (!msg || typeof msg !== "object" || msg.jsonrpc !== "2.0" || typeof msg.method !== "string") {
    return {
      response: {
        jsonrpc: "2.0",
        id: msg?.id ?? null,
        error: { code: -32600, message: "Invalid JSON-RPC 2.0 request" },
      },
      event: "invalid_request",
      isError: true,
    };
  }

  // Notifications carry no id and expect HTTP 202 with no JSON body.
  if (msg.id === undefined) {
    return { response: null, event: `notification:${msg.method}`, isError: false };
  }

  switch (msg.method) {
    case "initialize": {
      const requested = typeof msg.params?.protocolVersion === "string" ? msg.params.protocolVersion : "";
      const protocolVersion = SUPPORTED_PROTOCOL_VERSIONS.has(requested)
        ? requested
        : DEFAULT_PROTOCOL_VERSION;
      return {
        protocolVersion,
        event: "initialize",
        isError: false,
        response: {
          jsonrpc: "2.0",
          id: msg.id,
          result: {
            protocolVersion,
            capabilities: { tools: {} },
            serverInfo: {
              name: MCP_SERVER_NAME,
              version: MCP_SERVER_VERSION,
            },
            instructions:
              "bloodpkg is an unofficial, experimental, read-only package index for the Blood programming language. Always show caps, native FFI status, and commit SHA provenance and remind users to review source before installing.",
          },
        },
      };
    }

    case "ping":
      return {
        event: "ping",
        isError: false,
        response: { jsonrpc: "2.0", id: msg.id, result: {} },
      };

    case "tools/list":
      return {
        event: "tools/list",
        isError: false,
        response: { jsonrpc: "2.0", id: msg.id, result: { tools: MCP_TOOLS } },
      };

    case "tools/call": {
      const toolName = msg.params?.name;
      const toolArgs = msg.params?.arguments;
      try {
        const result = await callMcpTool(toolName, toolArgs);
        return {
          event: `tools/call:${String(toolName)}`,
          isError: false,
          response: {
            jsonrpc: "2.0",
            id: msg.id,
            result: {
              content: [{ type: "text", text: JSON.stringify(result, null, 2) }],
            },
          },
        };
      } catch (err) {
        return {
          event: `tools/call:${String(toolName)}`,
          isError: true,
          response: {
            jsonrpc: "2.0",
            id: msg.id,
            result: {
              content: [
                {
                  type: "text",
                  text: `Error: ${err instanceof Error ? err.message : "Failed to query bloodpkg index."}`,
                },
              ],
              isError: true,
            },
          },
        };
      }
    }

    default:
      return {
        event: `unknown:${msg.method}`,
        isError: true,
        response: {
          jsonrpc: "2.0",
          id: msg.id,
          error: { code: -32601, message: `Method not found: ${msg.method}` },
        },
      };
  }
}

export async function checkUpstreamHealth(apiBase = getMcpAPIBase()): Promise<boolean> {
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), 5_000);
  try {
    const res = await fetch(`${apiBase}/healthz`, {
      method: "GET",
      signal: controller.signal,
      cache: "no-store",
    });
    return res.ok;
  } catch {
    return false;
  } finally {
    clearTimeout(timer);
  }
}
