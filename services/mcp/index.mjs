#!/usr/bin/env node
/**
 * Read-only MCP stdio server for bloodpkg.com (experimental, index-only).
 * Zero external dependencies — requires Node.js >= 18.
 *
 * Environment variables:
 *   BLOODPKG_API_URL   Absolute API base URL (default: https://api.bloodpkg.com)
 *   BLOODPKG_SITE_URL  Absolute web base URL (default: https://bloodpkg.com)
 */

import readline from "node:readline";
import { pathToFileURL } from "node:url";

const SERVER_NAME = "bloodpkg-mcp";
const SERVER_VERSION = "0.1.0";
const DEFAULT_PROTOCOL = "2024-11-05";
const SUPPORTED_PROTOCOLS = new Set(["2024-11-05", "2025-03-26", "2025-06-18"]);
const REQUEST_TIMEOUT_MS = 10_000;

function normalizeBaseURL(raw, fallback) {
  const candidate = (raw || fallback).trim().replace(/\/+$/, "");
  let parsed;
  try {
    parsed = new URL(candidate);
  } catch {
    throw new Error(`Invalid URL configured: ${candidate}`);
  }
  if (parsed.protocol !== "https:" && parsed.protocol !== "http:") {
    throw new Error(`Unsupported URL protocol (${parsed.protocol}) in ${candidate}`);
  }
  return parsed.toString().replace(/\/+$/, "");
}

export function getConfig(env = process.env) {
  return {
    apiBase: normalizeBaseURL(env.BLOODPKG_API_URL, "https://api.bloodpkg.com"),
    siteBase: normalizeBaseURL(env.BLOODPKG_SITE_URL, "https://bloodpkg.com"),
  };
}

const COORD_RE = /^([a-z0-9.-]+):([^/\s]+)\/([^/\s]+?)(?:\/\/(.+))?$/;
const GH_URL_RE = /^https?:\/\/(?:www\.)?github\.com\/([^/\s]+)\/([^/\s?#]+?)(?:\.git)?(?:\/(?:tree|blob)\/[^/]+\/(.+?))?\/?(?:[?#].*)?$/i;

export function parseCoord(raw) {
  const s = String(raw || "").trim();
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

export function buildPackageURL(siteBase, pkg) {
  const base = `${siteBase}/p/${encodeURIComponent(pkg.source_host)}/${encodeURIComponent(pkg.owner)}/${encodeURIComponent(pkg.repo)}`;
  if (!pkg.subpath) return base;
  return `${base}?subpath=${encodeURIComponent(pkg.subpath)}`;
}

export function explainSemantics(capsMode, caps, hasFFI, tagMutationsCount = 0) {
  const notes = [];
  if (capsMode === "empty_restricted" && hasFFI) {
    notes.push("Declares caps: [] (no direct Blood host capabilities), yet includes native FFI code outside Blood's capability sandbox.");
  } else if (capsMode === "empty_restricted") {
    notes.push("Declares caps: [] (no direct Blood host capabilities) and no native FFI.");
  } else if (capsMode === "omitted_all_local_none_fetched") {
    notes.push("caps field is omitted: Blood allows ALL host capabilities when run locally and NONE when fetched as a dependency. Do not treat as equivalent to caps: [].");
  } else if (capsMode === "parse_failed") {
    notes.push("Manifest parsing failed; inspect raw package.blood and source directly before use.");
  } else {
    const list = Array.isArray(caps) && caps.length > 0 ? caps.map((c) => `.${c}`).join(", ") : "none listed";
    notes.push(`Explicit runtime capabilities declared: ${list}.`);
  }
  if (hasFFI && capsMode !== "empty_restricted") {
    notes.push("Declares native FFI (ffi: .Some { ... }), which runs C/Obj-C/Win32 code outside Blood's capability sandbox.");
  }
  if (tagMutationsCount > 0) {
    notes.push(`Tag mutation history recorded (${tagMutationsCount} event${tagMutationsCount === 1 ? "" : "s"}). Prefer commit SHA pinning.`);
  }
  return notes;
}

function summarizePackage(pkg, siteBase) {
  return {
    canonical_coord: pkg.canonical_coord,
    name: pkg.manifest_name,
    description: pkg.description || "",
    official: Boolean(pkg.is_official),
    archived: Boolean(pkg.is_archived),
    caps_mode: pkg.latest_caps_mode,
    caps: pkg.latest_caps || [],
    has_ffi: Boolean(pkg.latest_has_ffi),
    latest_ref: pkg.latest_ref || "",
    latest_sha: pkg.latest_sha || "",
    license: pkg.license_spdx || "",
    stars: pkg.stars ?? 0,
    last_commit_at: pkg.last_commit_at || null,
    trust_flags: (pkg.trust_flags || []).map((f) => f.code),
    page_url: buildPackageURL(siteBase, pkg),
  };
}

function clampLimit(raw, fallback = 10) {
  const n = Number(raw);
  if (!Number.isFinite(n)) return fallback;
  return Math.max(1, Math.min(50, Math.floor(n)));
}

async function fetchJSON(url, fetchImpl = fetch) {
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), REQUEST_TIMEOUT_MS);
  try {
    const res = await fetchImpl(url, {
      method: "GET",
      headers: { Accept: "application/json", "User-Agent": `${SERVER_NAME}/${SERVER_VERSION}` },
      signal: controller.signal,
    });
    if (res.status === 404) {
      return { notFound: true, status: 404, data: null };
    }
    if (!res.ok) {
      const body = await res.json().catch(() => null);
      const msg = body?.error?.message || `HTTP ${res.status} from bloodpkg API`;
      throw new Error(msg);
    }
    return { notFound: false, status: res.status, data: await res.json() };
  } catch (err) {
    if (err?.name === "AbortError") {
      throw new Error(`bloodpkg API request timed out after ${REQUEST_TIMEOUT_MS}ms`);
    }
    throw err;
  } finally {
    clearTimeout(timer);
  }
}

async function resolvePackage(target, cfg, fetchImpl = fetch) {
  const trimmed = String(target || "").trim();
  if (!trimmed) {
    throw new Error("A package coordinate (e.g. github:anomalyco/blood//pkg/abi) or package name is required.");
  }

  const parsed = parseCoord(trimmed);
  if (parsed) {
    const sp = parsed.subpath ? `?subpath=${encodeURIComponent(parsed.subpath)}` : "";
    const url = `${cfg.apiBase}/v1/packages/${encodeURIComponent(parsed.host)}/${encodeURIComponent(parsed.owner)}/${encodeURIComponent(parsed.repo)}${sp}`;
    const res = await fetchJSON(url, fetchImpl);
    if (res.notFound || !res.data) {
      throw new Error(`Package not found in index: ${trimmed}`);
    }
    return res.data;
  }

  // Fallback: look up by flat name via search, refusing to guess silently when ambiguous.
  const searchURL = `${cfg.apiBase}/v1/packages?q=${encodeURIComponent(trimmed)}&sort=relevance&limit=10`;
  const searchRes = await fetchJSON(searchURL, fetchImpl);
  const items = searchRes.data?.items || [];
  if (items.length === 0) {
    throw new Error(`No indexed Blood package matched "${trimmed}". Try a canonical coordinate like github:owner/repo.`);
  }
  const lower = trimmed.toLowerCase();
  const exact = items.filter((it) => String(it.manifest_name || "").toLowerCase() === lower);
  const chosen = exact.length === 1 ? exact[0] : exact.length === 0 && items.length === 1 ? items[0] : null;
  if (!chosen) {
    const candidates = (exact.length > 1 ? exact : items)
      .slice(0, 6)
      .map((it) => `${it.canonical_coord} (${it.manifest_name})`)
      .join(", ");
    throw new Error(`Multiple packages matched "${trimmed}". Pass a canonical coordinate: ${candidates}`);
  }
  const sp = chosen.subpath ? `?subpath=${encodeURIComponent(chosen.subpath)}` : "";
  const detURL = `${cfg.apiBase}/v1/packages/${encodeURIComponent(chosen.source_host)}/${encodeURIComponent(chosen.owner)}/${encodeURIComponent(chosen.repo)}${sp}`;
  const detRes = await fetchJSON(detURL, fetchImpl);
  if (detRes.notFound || !detRes.data) {
    throw new Error(`Matched ${chosen.canonical_coord} but failed to load package details.`);
  }
  return detRes.data;
}

export const TOOLS = [
  {
    name: "search_packages",
    description:
      "Search the read-only bloodpkg index for Blood packages with optional filters for official origin, native FFI usage, and declared capabilities (caps). Experimental unofficial index; inspect source before installing.",
    inputSchema: {
      type: "object",
      properties: {
        query: { type: "string", description: "Search term matching package name, description, owner, repo, or coordinate." },
        official: { type: "boolean", description: "Filter to first-party anomalyco/blood packages (true) or community packages (false)." },
        ffi: { type: "boolean", description: "Filter by native FFI usage (true = uses ffi, false = no ffi)." },
        cap: { type: "string", description: "Filter by required runtime capability (e.g. Fs, Net, Clock, Env, Stdio, Process, Random, Db, Scheduler, Tty)." },
        caps: { type: "string", description: "Alias for cap." },
        caps_mode: {
          type: "string",
          enum: ["empty_restricted", "explicit_list", "omitted_all_local_none_fetched", "parse_failed"],
          description: "Filter by declared caps mode.",
        },
        limit: { type: "integer", minimum: 1, maximum: 50, default: 10, description: "Max results to return (1–50)." },
      },
      additionalProperties: false,
    },
    annotations: { readOnlyHint: true, destructiveHint: false, idempotentHint: true, openWorldHint: true },
  },
  {
    name: "get_package",
    description:
      "Fetch full metadata and provenance for one indexed Blood package by canonical coordinate (github:owner/repo or github:owner/repo//subpath), GitHub URL, or unambiguous package name.",
    inputSchema: {
      type: "object",
      properties: {
        target: { type: "string", description: "Canonical coordinate, GitHub URL, or package name." },
      },
      required: ["target"],
      additionalProperties: false,
    },
    annotations: { readOnlyHint: true, destructiveHint: false, idempotentHint: true, openWorldHint: true },
  },
  {
    name: "get_install_command",
    description:
      "Return a SHA-pinned `blood pkg add` install command for an indexed Blood package when a 40-character commit SHA is available, or clearly report an unpinned tag/branch fallback.",
    inputSchema: {
      type: "object",
      properties: {
        target: { type: "string", description: "Canonical coordinate, GitHub URL, or package name." },
      },
      required: ["target"],
      additionalProperties: false,
    },
    annotations: { readOnlyHint: true, destructiveHint: false, idempotentHint: true, openWorldHint: true },
  },
  {
    name: "list_recent",
    description:
      "List recently updated or newly indexed Blood packages from bloodpkg, including caps mode, native FFI status, latest ref, and commit SHA.",
    inputSchema: {
      type: "object",
      properties: {
        mode: {
          type: "string",
          enum: ["updated", "newest"],
          default: "updated",
          description: "'updated' orders by latest commit time; 'newest' orders by repository creation/index date.",
        },
        limit: { type: "integer", minimum: 1, maximum: 50, default: 10, description: "Max results to return (1–50)." },
      },
      additionalProperties: false,
    },
    annotations: { readOnlyHint: true, destructiveHint: false, idempotentHint: true, openWorldHint: true },
  },
];

export async function callTool(name, args = {}, cfg = getConfig(), fetchImpl = fetch) {
  switch (name) {
    case "search_packages": {
      const sp = new URLSearchParams();
      if (typeof args.query === "string" && args.query.trim()) sp.set("q", args.query.trim());
      if (typeof args.official === "boolean") sp.set("official", String(args.official));
      if (typeof args.ffi === "boolean") sp.set("ffi", String(args.ffi));
      const rawCap = typeof args.cap === "string" ? args.cap : typeof args.caps === "string" ? args.caps : "";
      const cleanCap = rawCap.trim().replace(/^\./, "");
      if (cleanCap) sp.set("cap", cleanCap);
      if (typeof args.caps_mode === "string" && args.caps_mode.trim()) sp.set("caps_mode", args.caps_mode.trim());
      sp.set("limit", String(clampLimit(args.limit, 10)));
      sp.set("sort", sp.has("q") ? "relevance" : "stars");

      const res = await fetchJSON(`${cfg.apiBase}/v1/packages?${sp.toString()}`, fetchImpl);
      const data = res.data || { items: [], total: 0 };
      return {
        experimental: true,
        source: cfg.apiBase,
        total: data.total ?? 0,
        items: (data.items || []).map((p) => summarizePackage(p, cfg.siteBase)),
        note: "Index-only unofficial registry. Inspect source, caps, native ffi, and commit SHA before installing.",
      };
    }

    case "get_package": {
      const pkg = await resolvePackage(args.target, cfg, fetchImpl);
      const mutations = Array.isArray(pkg.tag_mutations) ? pkg.tag_mutations : [];
      return {
        experimental: true,
        canonical_coord: pkg.canonical_coord,
        name: pkg.manifest_name,
        description: pkg.description || "",
        repo_url: pkg.repo_url,
        subpath: pkg.subpath || "",
        page_url: buildPackageURL(cfg.siteBase, pkg),
        official: Boolean(pkg.is_official),
        archived: Boolean(pkg.is_archived),
        caps_mode: pkg.latest_caps_mode,
        runtime_caps: pkg.latest_caps || [],
        test_caps: pkg.latest_detail?.test_caps || [],
        has_ffi: Boolean(pkg.latest_has_ffi),
        ffi_summary: pkg.latest_detail?.ffi_summary || { enabled: Boolean(pkg.latest_has_ffi) },
        latest_ref: pkg.latest_ref || "",
        latest_sha: pkg.latest_sha || "",
        license: pkg.license_spdx || "",
        stars: pkg.stars ?? 0,
        last_commit_at: pkg.last_commit_at || null,
        tag_mutations_count: mutations.length,
        trust_flags: (pkg.trust_flags || []).map((f) => ({ code: f.code, severity: f.severity, message: f.message })),
        interpretation: explainSemantics(pkg.latest_caps_mode, pkg.latest_caps, Boolean(pkg.latest_has_ffi), mutations.length),
        review_note: "Automatically indexed from public Git without executing code. Review source and package.blood before use.",
      };
    }

    case "get_install_command": {
      const pkg = await resolvePackage(args.target, cfg, fetchImpl);
      const hasSHA = typeof pkg.latest_sha === "string" && /^[0-9a-f]{40}$/i.test(pkg.latest_sha);
      const pinned = Boolean(hasSHA && pkg.install_sha);
      const command = pinned ? pkg.install_sha : pkg.install_tag || "";
      if (!command) {
        throw new Error(`No install command is available for ${pkg.canonical_coord}. Inspect ${pkg.repo_url} directly.`);
      }
      const mutations = Array.isArray(pkg.tag_mutations) ? pkg.tag_mutations : [];
      const warnings = [];
      if (!pinned) {
        warnings.push("Commit SHA unavailable — falling back to a mutable Git ref/tag. Verify the resolved commit before use.");
      }
      if (pkg.latest_caps_mode === "omitted_all_local_none_fetched") {
        warnings.push("caps field is omitted (allows all locally, none when fetched).");
      }
      if (pkg.latest_has_ffi) {
        warnings.push("Package declares native FFI code outside Blood's capability sandbox.");
      }
      if (mutations.length > 0) {
        warnings.push(`Tag mutation history recorded (${mutations.length} event${mutations.length === 1 ? "" : "s"}).`);
      }
      return {
        experimental: true,
        canonical_coord: pkg.canonical_coord,
        command,
        pinned,
        latest_ref: pkg.latest_ref || "",
        latest_sha: pkg.latest_sha || "",
        fallback_tag_command: pkg.install_tag || "",
        page_url: buildPackageURL(cfg.siteBase, pkg),
        warnings,
        review_note: "Review source code, package.blood, caps, and native ffi before running this command.",
      };
    }

    case "list_recent": {
      const sort = args.mode === "newest" ? "newest" : "updated";
      const limit = clampLimit(args.limit, 10);
      const res = await fetchJSON(`${cfg.apiBase}/v1/packages?sort=${sort}&limit=${limit}`, fetchImpl);
      const data = res.data || { items: [], total: 0 };
      return {
        experimental: true,
        mode: sort,
        total_indexed: data.total ?? 0,
        items: (data.items || []).map((p) => summarizePackage(p, cfg.siteBase)),
      };
    }

    default:
      throw new Error(`Unknown tool: ${name}`);
  }
}

export async function handleRPC(msg, cfg = getConfig(), fetchImpl = fetch) {
  if (!msg || typeof msg !== "object" || msg.jsonrpc !== "2.0") {
    return {
      jsonrpc: "2.0",
      id: msg?.id ?? null,
      error: { code: -32600, message: "Invalid JSON-RPC 2.0 request" },
    };
  }
  // Notifications have no id and require no response.
  if (msg.id === undefined) return null;

  switch (msg.method) {
    case "initialize": {
      const reqVer = msg.params?.protocolVersion;
      const protocolVersion = SUPPORTED_PROTOCOLS.has(reqVer) ? reqVer : DEFAULT_PROTOCOL;
      return {
        jsonrpc: "2.0",
        id: msg.id,
        result: {
          protocolVersion,
          capabilities: { tools: {} },
          serverInfo: { name: SERVER_NAME, version: SERVER_VERSION },
        },
      };
    }
    case "ping":
      return { jsonrpc: "2.0", id: msg.id, result: {} };
    case "tools/list":
      return { jsonrpc: "2.0", id: msg.id, result: { tools: TOOLS } };
    case "tools/call": {
      const toolName = msg.params?.name;
      const toolArgs = msg.params?.arguments ?? {};
      try {
        const result = await callTool(toolName, toolArgs, cfg, fetchImpl);
        return {
          jsonrpc: "2.0",
          id: msg.id,
          result: {
            content: [{ type: "text", text: JSON.stringify(result, null, 2) }],
          },
        };
      } catch (err) {
        return {
          jsonrpc: "2.0",
          id: msg.id,
          result: {
            content: [{ type: "text", text: `Error: ${err instanceof Error ? err.message : String(err)}` }],
            isError: true,
          },
        };
      }
    }
    default:
      return {
        jsonrpc: "2.0",
        id: msg.id,
        error: { code: -32601, message: `Method not found: ${msg.method}` },
      };
  }
}

function startStdio() {
  let cfg;
  try {
    cfg = getConfig();
  } catch (err) {
    process.stderr.write(`[${SERVER_NAME}] config error: ${err.message}\n`);
    process.exit(1);
  }

  const rl = readline.createInterface({ input: process.stdin, crlfDelay: Infinity });
  rl.on("line", async (line) => {
    const trimmed = line.trim();
    if (!trimmed) return;
    let msg;
    try {
      msg = JSON.parse(trimmed);
    } catch {
      process.stdout.write(
        `${JSON.stringify({ jsonrpc: "2.0", id: null, error: { code: -32700, message: "Parse error" } })}\n`,
      );
      return;
    }
    const resp = await handleRPC(msg, cfg);
    if (resp) {
      process.stdout.write(`${JSON.stringify(resp)}\n`);
    }
  });
}

if (import.meta.url === pathToFileURL(process.argv[1] || "").href) {
  startStdio();
}
