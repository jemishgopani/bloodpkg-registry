import type { Metadata } from "next";
import Link from "next/link";
import { buildPageMetadata } from "@/lib/seo";

export const metadata: Metadata = buildPageMetadata({
  title: "Agents & MCP — bloodpkg",
  description:
    "How coding agents can query bloodpkg for Blood package discovery, caps and native FFI inspection, and SHA-pinned commit provenance via /v1 JSON API, /llms.txt, and the read-only MCP server.",
  path: "/agents",
});

const CURL_EXAMPLES = `# Compact snapshot of indexed packages (for local ranking or lookup)
curl -sS https://bloodpkg.com/v1/index.json | jq '.packages | length'

# Search pure (no FFI) official packages matching "arrow"
curl -sS 'https://api.bloodpkg.com/v1/packages?q=arrow&caps_mode=empty_restricted&ffi=false&official=true&limit=10'

# Inspect one package (use ?subpath= for monorepos)
curl -sS 'https://api.bloodpkg.com/v1/packages/github/anomalyco/blood?subpath=pkg%2Fabi'

# Check recent moved Git tags (tag mutations)
curl -sS 'https://api.bloodpkg.com/v1/mutations?limit=20'`;

const MCP_CONFIG = `{
  "mcpServers": {
    "bloodpkg": {
      "command": "node",
      "args": ["/path/to/bloodpkg-registry/services/mcp/index.mjs"],
      "env": {
        "BLOODPKG_API_URL": "https://api.bloodpkg.com",
        "BLOODPKG_SITE_URL": "https://bloodpkg.com"
      }
    }
  }
}`;

export default function AgentsPage() {
  return (
    <div>
      <section className="bp-band" style={{ paddingBlockStart: "2.5rem" }}>
        <div className="bp-rail">
          <h1 className="bp-heading">AGENTS</h1>
          <p className="bp-rail-copy">
            read-only machine interfaces for discovery, capability inspection, and SHA-pinned provenance.
          </p>
          <Link href="/docs" className="bp-rail-link">
            docs &amp; api ↗
          </Link>
        </div>

        <div className="stack">
          <p style={{ margin: 0, maxInlineSize: "66ch" }}>
            <code>bloodpkg.com</code> exposes structured, read-only metadata so coding agents can look up Blood
            packages and inspect provenance before suggesting an install command. No authentication is required for
            public read endpoints or the MCP server.
          </p>

          <div className="note-line note-warn" style={{ maxInlineSize: "66ch" }}>
            <strong>experimental — unofficial &amp; index-only.</strong> bloodpkg does not host packages, execute
            package code, or perform security audits. Agents should surface declared <code>caps</code>, native{" "}
            <code>ffi</code> status, and exact commit SHA to the user and recommend inspecting source before running{" "}
            <code>blood pkg add</code>.
          </div>

          <div className="stack" style={{ gap: "0.45rem" }}>
            <span className="bp-cue">what agents can do</span>
            <ul className="muted small" style={{ margin: 0, paddingInlineStart: "1.2rem", lineHeight: 1.8 }}>
              <li>search packages by query, origin (<code>official</code>/community), capability, and FFI status</li>
              <li>inspect declared runtime <code>caps</code>, <code>test_caps</code>, and native <code>ffi</code> blocks</li>
              <li>retrieve canonical Git coordinates, latest refs, and 40-char commit SHA provenance</li>
              <li>generate SHA-pinned <code>blood pkg add</code> commands (or flag unpinned mutable fallbacks)</li>
            </ul>
          </div>
        </div>
      </section>

      <section className="bp-band">
        <div className="bp-rail">
          <h2 className="bp-heading">INTERFACES</h2>
          <p className="bp-rail-copy">
            pick the simplest read interface your environment supports.
          </p>
        </div>
        <div className="table-wrapper" tabIndex={0} role="region" aria-label="Available agent interfaces">
          <table className="data-table">
            <thead>
              <tr>
                <th>interface</th>
                <th>location</th>
                <th>notes</th>
              </tr>
            </thead>
            <tbody>
              <tr>
                <th>web ui</th>
                <td data-label="location"><Link href="/packages" className="bp-text-link">/packages</Link></td>
                <td data-label="notes" className="muted">human review of raw <code>package.blood</code>, diffs, and provenance summary</td>
              </tr>
              <tr>
                <th>json api</th>
                <td data-label="location" className="mono">https://api.bloodpkg.com/v1</td>
                <td data-label="notes" className="muted">versioned read endpoints (also proxied at <code>https://bloodpkg.com/v1/*</code>)</td>
              </tr>
              <tr>
                <th>llms.txt</th>
                <td data-label="location"><a href="/llms.txt" className="bp-text-link">/llms.txt ↗</a></td>
                <td data-label="notes" className="muted">concise plain-text registry overview and endpoint summary</td>
              </tr>
              <tr>
                <th>atom feeds</th>
                <td data-label="location" className="mono">
                  <a href="/feed.xml" className="bp-text-link">/feed.xml</a> ·{" "}
                  <a href="/security/feed.xml" className="bp-text-link">/security/feed.xml</a>
                </td>
                <td data-label="notes" className="muted">recently updated packages and moved Git tag watchfeed</td>
              </tr>
              <tr>
                <th>mcp server</th>
                <td data-label="location" className="mono">services/mcp/index.mjs</td>
                <td data-label="notes" className="muted">read-only stdio MCP server (Node &ge; 18, zero external deps)</td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>

      <section className="bp-band">
        <div className="bp-rail">
          <h2 className="bp-heading">API EXAMPLES</h2>
          <p className="bp-rail-copy">
            absolute URLs, no auth required for read endpoints.
          </p>
        </div>
        <pre className="manifest-code" style={{ maxInlineSize: "100%" }}>
          <code>{CURL_EXAMPLES}</code>
        </pre>
      </section>

      <section id="semantics" className="bp-band">
        <div className="bp-rail">
          <h2 className="bp-heading">SEMANTICS</h2>
          <p className="bp-rail-copy">
            critical rules when reasoning about Blood manifests.
          </p>
          <Link href="/docs#security" className="bp-rail-link">
            full security docs ↗
          </Link>
        </div>
        <div className="stack">
          <div className="note-line note-ok">
            <strong>caps: []</strong> — declares no direct Blood host capabilities. Still check{" "}
            <code>has_ffi</code>: a package with <code>caps: []</code> can still compile native C/Obj-C/Win32 code.
          </div>
          <div className="note-line note-warn">
            <strong>omitted caps</strong> — allows <em>all</em> host capabilities locally and <em>none</em> when
            fetched as a dependency. Never treat omitted <code>caps</code> as equivalent to <code>caps: []</code>.
          </div>
          <div className="note-line note-high">
            <strong>native ffi</strong> — <code>ffi: .Some {"{ ... }"}</code> runs native code outside Blood&apos;s
            capability sandbox. Always call it out explicitly before recommending installation.
          </div>
          <div className="note-line note-info">
            <strong>commit SHA vs tag</strong> — Git tags are mutable. Prefer the 40-char <code>latest_sha</code>{" "}
            from <code>install_sha</code>; if unavailable, warn that a tag/branch fallback can move.
          </div>
        </div>
      </section>

      <section id="mcp" className="bp-band bp-band-last">
        <div className="bp-rail">
          <h2 className="bp-heading">MCP SERVER</h2>
          <p className="bp-rail-copy">
            read-only stdio server wrapping <code>/v1</code>. no write tools, no package execution.
          </p>
          <a
            href="https://github.com/jemishgopani/bloodpkg-registry/tree/main/services/mcp"
            target="_blank"
            rel="noreferrer"
            className="bp-rail-link"
          >
            services/mcp readme ↗
          </a>
        </div>

        <div className="stack-lg">
          <div className="table-wrapper" tabIndex={0} role="region" aria-label="MCP tools">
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
                  <td data-label="inputs" className="mono muted">query, official, ffi, cap, caps_mode, limit</td>
                  <td data-label="returns" className="muted">matching packages with caps, FFI, ref, SHA, and page URL</td>
                </tr>
                <tr>
                  <th className="mono">get_package</th>
                  <td data-label="inputs" className="mono muted">target (coord, URL, or name)</td>
                  <td data-label="returns" className="muted">description, repo, subpath, caps, FFI, ref, SHA, license, notes</td>
                </tr>
                <tr>
                  <th className="mono">get_install_command</th>
                  <td data-label="inputs" className="mono muted">target (coord, URL, or name)</td>
                  <td data-label="returns" className="muted">SHA-pinned command (or marked tag fallback) + warnings</td>
                </tr>
                <tr>
                  <th className="mono">list_recent</th>
                  <td data-label="inputs" className="mono muted">mode (updated | newest), limit</td>
                  <td data-label="returns" className="muted">recently updated or newly indexed packages</td>
                </tr>
              </tbody>
            </table>
          </div>

          <div className="stack" style={{ gap: "0.55rem" }}>
            <span className="bp-cue">stdio client config (node &ge; 18, no install required)</span>
            <pre className="manifest-code">
              <code>{MCP_CONFIG}</code>
            </pre>
            <p className="small dim" style={{ margin: 0 }}>
              run directly with <code>node services/mcp/index.mjs</code>. override endpoints via{" "}
              <code>BLOODPKG_API_URL</code> and <code>BLOODPKG_SITE_URL</code>.
            </p>
          </div>
        </div>
      </section>
    </div>
  );
}
