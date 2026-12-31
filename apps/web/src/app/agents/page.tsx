import type { Metadata } from "next";
import Link from "next/link";
import { buildPageMetadata } from "@/lib/seo";

export const metadata: Metadata = buildPageMetadata({
  title: "Agents & Hosted MCP - bloodpkg",
  description:
    "Connect coding agents to the hosted, read-only bloodpkg MCP server at https://bloodpkg.com/mcp with zero local setup - search Blood packages, inspect caps and native FFI, and get SHA-pinned install commands.",
  path: "/agents",
});

const CLAUDE_CODE_CMD = `claude mcp add --transport http bloodpkg https://bloodpkg.com/mcp`;

const CLAUDE_DESKTOP_JSON = `{
  "mcpServers": {
    "bloodpkg": {
      "command": "npx",
      "args": ["-y", "mcp-remote", "https://bloodpkg.com/mcp"]
    }
  }
}`;

const CURSOR_JSON = `{
  "mcpServers": {
    "bloodpkg": {
      "url": "https://bloodpkg.com/mcp"
    }
  }
}`;

const CONTINUE_YAML = `name: bloodpkg
version: 0.1.0
schema: v1
mcpServers:
  - name: bloodpkg
    type: streamable-http
    url: https://bloodpkg.com/mcp`;

const WINDSURF_JSON = `{
  "mcpServers": {
    "bloodpkg": {
      "serverUrl": "https://bloodpkg.com/mcp"
    }
  }
}`;

const GENERIC_HTTP = `# Discovery metadata
curl -sS https://bloodpkg.com/mcp

# Health check
curl -sS https://bloodpkg.com/mcp/health

# Call list_tools via Streamable HTTP JSON-RPC 2.0
curl -sS -X POST https://bloodpkg.com/mcp \\
  -H 'Content-Type: application/json' \\
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/list"}'`;

const CURL_EXAMPLES = `# Compact snapshot of indexed packages
curl -sS https://bloodpkg.com/v1/index.json | jq '.packages | length'

# Search pure (no FFI) official packages matching "http"
curl -sS 'https://api.bloodpkg.com/v1/packages?q=http&caps_mode=empty_restricted&ffi=false&official=true&limit=10'

# Inspect one package (use ?subpath= for monorepos)
curl -sS 'https://api.bloodpkg.com/v1/packages/github/anomalyco/blood?subpath=pkg%2Fabi'

# Recent moved Git tags (tag mutations)
curl -sS 'https://api.bloodpkg.com/v1/mutations?limit=20'`;

export default function AgentsPage() {
  return (
    <div>
      <section className="bp-band" style={{ paddingBlockStart: "2.5rem" }}>
        <div className="bp-rail">
          <h1 className="bp-heading">AGENTS &amp; MCP</h1>
          <p className="bp-rail-copy">
            hosted, read-only MCP endpoint with zero local setup and no auth required.
          </p>
          <a href="#setup" className="bp-rail-link">
            setup guides ↓
          </a>
          <Link href="/docs" className="bp-rail-link">
            docs &amp; api ↗
          </Link>
        </div>

        <div className="stack">
          <p style={{ margin: 0, maxInlineSize: "66ch" }}>
            bloodpkg exposes a publicly hosted, read-only Model Context Protocol (MCP) server directly over Streamable
            HTTP so coding agents can query Blood package metadata, <code>caps</code>, native <code>ffi</code> status,
            and commit SHA provenance without installing anything locally.
          </p>

          <div className="note-line note-info" style={{ maxInlineSize: "66ch" }}>
            <div className="small dim" style={{ textTransform: "uppercase", letterSpacing: "0.06em" }}>
              hosted mcp endpoint
            </div>
            <div className="mono" style={{ color: "var(--bp-ink-bright)", fontSize: "0.95rem", marginBlock: "0.2rem" }}>
              https://bloodpkg.com/mcp
            </div>
            <div className="small muted">
              read-only · no auth required · rate-limited · health check at{" "}
              <a href="/mcp/health" className="bp-text-link">/mcp/health ↗</a>
            </div>
          </div>

          <div className="note-line note-warn" style={{ maxInlineSize: "66ch" }}>
            <strong>experimental - unofficial &amp; index-only.</strong> bloodpkg does not host packages, execute
            code, or perform security audits. Tool descriptions remind agents to show <code>caps</code>, native{" "}
            <code>ffi</code>, and commit SHA and advise reviewing source before installing.
          </div>

          <div className="stack" style={{ gap: "0.45rem" }}>
            <span className="bp-cue">example prompts</span>
            <ul className="muted small" style={{ margin: 0, paddingInlineStart: "1.2rem", lineHeight: 1.85 }}>
              <li>&ldquo;Search Blood packages for HTTP&rdquo;</li>
              <li>&ldquo;Show caps and FFI for github:anomalyco/blood//pkg/abi&rdquo;</li>
              <li>&ldquo;Give me a SHA-pinned install command for package abi&rdquo;</li>
              <li>&ldquo;List recently updated Blood packages&rdquo;</li>
            </ul>
          </div>
        </div>
      </section>

      <section id="tools" className="bp-band">
        <div className="bp-rail">
          <h2 className="bp-heading">TOOLS</h2>
          <p className="bp-rail-copy">
            4 strictly read-only tools. no write or admin tools are exposed.
          </p>
        </div>
        <div className="table-wrapper" tabIndex={0} role="region" aria-label="Hosted MCP tools">
          <table className="data-table">
            <thead>
              <tr>
                <th>tool</th>
                <th>inputs</th>
                <th>returns</th>
              </tr>
            </thead>
            <tbody>
              <tr>
                <th className="mono">search_packages</th>
                <td data-label="inputs" className="mono muted">query, official, ffi, caps_mode, cap, limit</td>
                <td data-label="returns" className="muted">name, coordinate, description, caps summary, FFI flag, latest ref, SHA</td>
              </tr>
              <tr>
                <th className="mono">get_package</th>
                <td data-label="inputs" className="mono muted">target (coord, GitHub URL, or name)</td>
                <td data-label="returns" className="muted">full public metadata, repo URL, subpath, caps, FFI, ref, commit SHA, license, updated time</td>
              </tr>
              <tr>
                <th className="mono">get_install_command</th>
                <td data-label="inputs" className="mono muted">target (coord, GitHub URL, or name)</td>
                <td data-label="returns" className="muted">SHA-pinned <code>blood pkg add</code> command, or clearly marked mutable ref fallback</td>
              </tr>
              <tr>
                <th className="mono">list_recent</th>
                <td data-label="inputs" className="mono muted">mode (updated | newest), limit</td>
                <td data-label="returns" className="muted">recently updated or newly indexed packages</td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>

      <section id="setup" className="bp-band">
        <div className="bp-rail">
          <h2 className="bp-heading">SETUP GUIDES</h2>
          <p className="bp-rail-copy">
            copy-paste configurations for major coding agents using <code>https://bloodpkg.com/mcp</code>.
          </p>
        </div>

        <div className="stack-lg">
          <div className="stack" style={{ gap: "0.55rem" }}>
            <h3 className="bp-why-title">1. Claude Code &amp; Claude Desktop</h3>
            <p className="small muted" style={{ margin: 0 }}>
              <strong>Claude Code:</strong> run in your terminal to add the hosted HTTP server directly.
            </p>
            <pre className="manifest-code"><code>{CLAUDE_CODE_CMD}</code></pre>
            <p className="small muted" style={{ margin: 0 }}>
              <strong>Claude Desktop:</strong> add to <code>~/Library/Application Support/Claude/claude_desktop_config.json</code>{" "}
              (macOS) or <code>%APPDATA%\Claude\claude_desktop_config.json</code> (Windows), using <code>mcp-remote</code>{" "}
              if your build requires a stdio bridge.
            </p>
            <pre className="manifest-code"><code>{CLAUDE_DESKTOP_JSON}</code></pre>
            <p className="small dim" style={{ margin: 0 }}>
              try: &ldquo;Search Blood packages for HTTP&rdquo; · read-only, experimental, unofficial index.
            </p>
          </div>

          <div className="stack" style={{ gap: "0.55rem", borderBlockStart: "1px solid var(--bp-rule-soft)", paddingBlockStart: "1.25rem" }}>
            <h3 className="bp-why-title">2. Cursor</h3>
            <p className="small muted" style={{ margin: 0 }}>
              Add to <code>.cursor/mcp.json</code> (project) or <code>~/.cursor/mcp.json</code> (global).
            </p>
            <pre className="manifest-code"><code>{CURSOR_JSON}</code></pre>
            <p className="small dim" style={{ margin: 0 }}>
              try: &ldquo;Show caps and FFI for github:anomalyco/blood//pkg/abi&rdquo; · read-only, experimental, unofficial index.
            </p>
          </div>

          <div className="stack" style={{ gap: "0.55rem", borderBlockStart: "1px solid var(--bp-rule-soft)", paddingBlockStart: "1.25rem" }}>
            <h3 className="bp-why-title">3. Continue</h3>
            <p className="small muted" style={{ margin: 0 }}>
              Save as <code>.continue/mcpServers/bloodpkg.yaml</code> (or merge into <code>~/.continue/config.yaml</code>).
            </p>
            <pre className="manifest-code"><code>{CONTINUE_YAML}</code></pre>
            <p className="small dim" style={{ margin: 0 }}>
              try: &ldquo;Give me a SHA-pinned install command for package abi&rdquo; · read-only, experimental, unofficial index.
            </p>
          </div>

          <div className="stack" style={{ gap: "0.55rem", borderBlockStart: "1px solid var(--bp-rule-soft)", paddingBlockStart: "1.25rem" }}>
            <h3 className="bp-why-title">4. Windsurf</h3>
            <p className="small muted" style={{ margin: 0 }}>
              Add to <code>~/.codeium/windsurf/mcp_config.json</code>.
            </p>
            <pre className="manifest-code"><code>{WINDSURF_JSON}</code></pre>
            <p className="small dim" style={{ margin: 0 }}>
              try: &ldquo;Search Blood packages for HTTP&rdquo; · read-only, experimental, unofficial index.
            </p>
          </div>

          <div className="stack" style={{ gap: "0.55rem", borderBlockStart: "1px solid var(--bp-rule-soft)", paddingBlockStart: "1.25rem" }}>
            <h3 className="bp-why-title">5. Generic MCP Client</h3>
            <p className="small muted" style={{ margin: 0 }}>
              Point any Streamable HTTP MCP client at <code>https://bloodpkg.com/mcp</code> (no API key or bearer token).
              Prefer local stdio? Run <code>node services/mcp/index.mjs</code> from the repo.
            </p>
            <pre className="manifest-code"><code>{GENERIC_HTTP}</code></pre>
            <p className="small dim" style={{ margin: 0 }}>
              try: &ldquo;Show caps and FFI for github:owner/repo&rdquo; · read-only, experimental, unofficial index.
            </p>
          </div>
        </div>
      </section>

      <section id="semantics" className="bp-band">
        <div className="bp-rail">
          <h2 className="bp-heading">SEMANTICS</h2>
          <p className="bp-rail-copy">
            how agents should interpret Blood manifest fields.
          </p>
          <Link href="/docs#security" className="bp-rail-link">
            full security docs ↗
          </Link>
        </div>
        <div className="stack">
          <div className="note-line note-ok">
            <strong>caps: []</strong> - declares no direct Blood host capabilities. Always check <code>has_ffi</code> too.
          </div>
          <div className="note-line note-warn">
            <strong>omitted caps</strong> - allows <em>all</em> host capabilities locally and <em>none</em> when fetched.
            Never treat as equivalent to <code>caps: []</code>.
          </div>
          <div className="note-line note-high">
            <strong>native ffi</strong> - <code>ffi: .Some {"{ ... }"}</code> compiles C/Obj-C/Win32 code outside
            Blood&apos;s capability sandbox.
          </div>
          <div className="note-line note-info">
            <strong>commit SHA vs tag</strong> - Git tags are mutable. Prefer <code>install_sha</code> (40-char pin)
            and note explicitly when falling back to a tag/branch.
          </div>
        </div>
      </section>

      <section className="bp-band bp-band-last">
        <div className="bp-rail">
          <h2 className="bp-heading">REST &amp; FEEDS</h2>
          <p className="bp-rail-copy">
            direct HTTP alternatives alongside MCP.
          </p>
          <a href="/llms.txt" className="bp-rail-link">
            /llms.txt ↗
          </a>
        </div>
        <div className="stack">
          <pre className="manifest-code"><code>{CURL_EXAMPLES}</code></pre>
          <p className="small dim" style={{ margin: 0 }}>
            feeds: <a href="/feed.xml" className="bp-text-link">/feed.xml</a> ·{" "}
            <a href="/security/feed.xml" className="bp-text-link">/security/feed.xml</a> · source &amp; ops readme:{" "}
            <a
              href="https://github.com/jemishgopani/bloodpkg-registry/tree/main/services/mcp"
              target="_blank"
              rel="noreferrer"
              className="bp-text-link"
            >
              services/mcp ↗
            </a>
          </p>
        </div>
      </section>
    </div>
  );
}
