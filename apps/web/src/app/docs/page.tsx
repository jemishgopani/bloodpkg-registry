import type { Metadata } from "next";
import Link from "next/link";
import { buildPageMetadata } from "@/lib/seo";

export const metadata: Metadata = buildPageMetadata({
  title: "Docs & API — bloodpkg",
  description:
    "How bloodpkg indexes Blood packages from Git repositories, interprets caps and native FFI metadata, serves the /v1 JSON API, and handles takedown requests.",
  path: "/docs",
});

export default function DocsPage() {
  return (
    <div>
      <section className="bp-band" style={{ paddingBlockStart: "2.5rem" }}>
        <div className="bp-rail">
          <h1 className="bp-heading">DOCS</h1>
          <p className="bp-rail-copy">
            phase 1 is index-only. no third-party code is hosted or executed.
          </p>
          <Link href="/packages" className="bp-rail-link">
            browse index ↗
          </Link>
          <Link href="/agents" className="bp-rail-link">
            agents &amp; mcp ↗
          </Link>
        </div>
        <div className="stack">
          <p style={{ margin: 0, maxInlineSize: "66ch" }}>
            <code>bloodpkg.com</code> seeds first-party packages from <code>anomalyco/blood/pkg/*</code>,{" "}
            <Link href="/submit" className="bp-text-link">community submissions</Link>, and curated lists, parses each{" "}
            <code>package.blood</code> manifest, and resolves git tags to 40-character commit shas.
          </p>
          <p style={{ margin: 0, maxInlineSize: "66ch" }} className="muted">
            because multiple git repositories can declare the same <code>name</code>, packages are keyed by canonical
            git coordinate (<code>github:owner/repo</code> or <code>github:anomalyco/blood//pkg/http</code>).
          </p>
        </div>
      </section>

      <section id="security" className="bp-band">
        <div className="bp-rail">
          <h2 className="bp-heading">CAPS &amp; FFI</h2>
          <p className="bp-rail-copy">
            grounded in <code>anomalyco/blood/docs/guide/packages.md</code>.
          </p>
        </div>
        <div className="stack">
          <div className="note-line note-ok">
            <strong><Link href="/packages?caps_mode=empty_restricted&ffi=false" className="bp-text-link">caps: [] (pure)</Link></strong> — declares no direct blood host capabilities.
          </div>
          <div className="note-line note-warn">
            <strong><Link href="/packages?caps_mode=omitted_all_local_none_fetched" className="bp-text-link">caps omitted</Link></strong> — allows <em>all</em> host capabilities when run locally and <em>none</em>{" "}
            when fetched as a dependency. never treated as equivalent to <code>caps: []</code>.
          </div>
          <div className="note-line note-high">
            <strong><Link href="/packages?ffi=true" className="bp-text-link">native ffi</Link></strong> — <code>ffi: .Some {"{ ... }"}</code> compiles c / obj-c / win32 code outside
            blood&apos;s capability sandbox. flagged loudly when paired with <code>caps: []</code>.
          </div>
          <div className="note-line note-high">
            <strong>tag mutations</strong> — git tags are mutable. whenever a previously indexed tag resolves to a
            different commit sha, it is logged and flagged.
          </div>
        </div>
      </section>

      <section className="bp-band">
        <div className="bp-rail">
          <h2 className="bp-heading">PUBLIC API</h2>
          <p className="bp-rail-copy">
            openapi 3.1 contract lives in <code>docs/openapi.yaml</code>.
          </p>
        </div>
        <div className="stack small mono">
          {/* Raw text/JSON API route handlers intentionally use native anchors rather than RSC navigation. */}
          <div><a href="/llms.txt" className="bp-text-link">GET /llms.txt ↗</a> <span className="dim">— agent-ready summary</span></div>
          <div><Link href="/agents" className="bp-text-link">/agents ↗</Link> <span className="dim">— hosted MCP setup guides (Claude, Cursor, Continue, Windsurf)</span></div>
          <div><a href="/mcp" className="bp-text-link">POST /mcp ↗</a> <span className="dim">— hosted read-only MCP endpoint (<a href="/mcp/health" className="muted">health</a>)</span></div>
          <div><a href="/feed.xml" className="bp-text-link">GET /feed.xml ↗</a> <span className="dim">— Atom feed (recently updated packages)</span></div>
          <div><a href="/security/feed.xml" className="bp-text-link">GET /security/feed.xml ↗</a> <span className="dim">— Atom watchfeed (tag mutations)</span></div>
          <div><a href="/v1/index.json" className="bp-text-link">GET /v1/index.json ↗</a> <span className="dim">— compact catalog snapshot</span></div>
          {/* eslint-disable-next-line @next/next/no-html-link-for-pages */}
          <div><a href="/v1/stats" className="bp-text-link">GET /v1/stats ↗</a></div>
          <div className="muted">GET /v1/mutations?limit=</div>
          <div className="muted">GET /v1/packages?q=&amp;cap=&amp;caps_mode=&amp;official=&amp;ffi=&amp;sort=</div>
          <div className="muted">GET /v1/packages/github/&#123;owner&#125;/&#123;repo&#125;?subpath=</div>
          <div className="muted">GET /v1/packages/github/&#123;owner&#125;/&#123;repo&#125;/versions?subpath=</div>
          <div className="muted">GET /v1/packages/github/&#123;owner&#125;/&#123;repo&#125;/diff?from=&amp;to=&amp;subpath=</div>
          <div className="muted">GET /v1/packages/github/&#123;owner&#125;/&#123;repo&#125;/dependents?subpath=</div>
          <div className="muted">POST /v1/submissions · POST /v1/reports</div>
        </div>
      </section>

      <section id="issues" className="bp-band">
        <div className="bp-rail">
          <h2 className="bp-heading">ISSUES</h2>
          <p className="bp-rail-copy">
            where to report bugs, compromised packages, or security vulnerabilities.
          </p>
        </div>
        <div className="stack">
          <div className="note-line note-warn">
            <strong>indexed package issues</strong> — use the <strong>report package</strong> button in the moderation
            sidebar on any package page (or <code>POST /v1/reports</code>) for malware, moved tags, broken{" "}
            <code>package.blood</code> parsing, or impersonation.
          </div>
          <div className="note-line note-info">
            <strong>bloodpkg.com bugs &amp; requests</strong> — open an issue at{" "}
            <a
              href="https://github.com/jemishgopani/bloodpkg-registry/issues"
              target="_blank"
              rel="noreferrer"
              className="bp-text-link"
            >
              jemishgopani/bloodpkg-registry/issues ↗
            </a>
            .
          </div>
          <div className="note-line note-high">
            <strong>security vulnerabilities in bloodpkg.com</strong> — do not post exploit details publicly. submit a
            private report via{" "}
            <a
              href="https://github.com/jemishgopani/bloodpkg-registry/security/advisories/new"
              target="_blank"
              rel="noreferrer"
              className="bp-text-link"
            >
              GitHub Security Advisories ↗
            </a>
            .
          </div>
          <p style={{ margin: 0, maxInlineSize: "66ch" }} className="small muted">
            issues with the Blood compiler or <code>blood pkg</code> CLI itself belong upstream at{" "}
            <a
              href="https://github.com/anomalyco/blood/issues"
              target="_blank"
              rel="noreferrer"
              className="bp-text-link"
            >
              anomalyco/blood/issues ↗
            </a>
            .
          </p>
        </div>
      </section>

      <section id="takedown" className="bp-band bp-band-last">
        <div className="bp-rail">
          <h2 className="bp-heading">TAKEDOWN</h2>
          <p className="bp-rail-copy">
            independent community project.
          </p>
        </div>
        <p style={{ margin: 0, maxInlineSize: "66ch" }} className="muted">
          <code>bloodpkg.com</code> is unofficial and not affiliated with anomaly unless explicitly announced. package
          authors or rights holders may request delisting via the report workflow on any package page with proof of
          repository ownership.
        </p>
      </section>
    </div>
  );
}
