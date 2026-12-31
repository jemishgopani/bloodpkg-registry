import type { Metadata } from "next";
import Link from "next/link";
import { PackageCard } from "@/components/PackageCard";
import { fetchPackages, fetchStats } from "@/lib/api";
import { buildPageMetadata, serializeJsonLd, SITE_URL } from "@/lib/seo";

export const metadata: Metadata = buildPageMetadata({
  title: "bloodpkg — Provenance-first package index for Blood",
  description:
    "Transparent, provenance-first unofficial package index for Blood — inspect caps, native FFI status, raw package.blood manifests, and commit SHA before you install.",
  path: "/",
});

export const dynamic = "force-dynamic";

export default async function HomePage() {
  const [stats, recent] = await Promise.all([
    fetchStats(),
    fetchPackages({ sort: "stars", limit: "12" }),
  ]);

  const jsonLd = {
    "@context": "https://schema.org",
    "@type": "WebSite",
    name: "bloodpkg",
    url: SITE_URL,
    description:
      "Transparent, provenance-first unofficial community package index for the Blood programming language — caps, native FFI, and commit SHA before you install.",
    potentialAction: {
      "@type": "SearchAction",
      target: `${SITE_URL}/packages?q={search_term_string}`,
      "query-input": "required name=search_term_string",
    },
  };

  return (
    <div>
      <script
        type="application/ld+json"
        dangerouslySetInnerHTML={{ __html: serializeJsonLd(jsonLd) }}
      />
      <section className="bp-hero-wrap">
        <div className="bp-hero-pool" aria-hidden="true" />

        <div className="bp-lockup">
          <svg
            className="bp-lockup-mark"
            viewBox="0 0 24 32"
            fill="currentColor"
            aria-hidden="true"
          >
            <path d="M12 1L22 14.5C23.5 18 23.2 22.8 20.5 26.2C18.3 29 15.3 30.5 12 30.5C8.7 30.5 5.7 29 3.5 26.2C0.8 22.8 0.5 18 2 14.5L12 1ZM8.5 17.5L12 22.5L15.5 17.5L12 12.5L8.5 17.5Z" />
          </svg>
          <h1 className="bp-lockup-title">BLOODPKG</h1>
        </div>

        <p className="bp-hero-lead">
          Transparent, provenance-first package index for Blood —{" "}
          <span className="bp-hero-lead-break">
            <Link href="/packages?caps_mode=empty_restricted&ffi=false" className="bp-stamp">
              caps
            </Link>
            ,{" "}
            <Link href="/packages?ffi=true" className="bp-stamp">
              ffi
            </Link>
            , and{" "}
            <Link href="/docs#security" className="bp-stamp">
              commit sha
            </Link>{" "}
            before you install.
          </span>
        </p>

        <p className="bp-hero-warn">
          <strong>experimental</strong> — unofficial, index-only project for <code>anomalyco/blood</code>. no package
          hosting or code execution; review source before use.
        </p>

        <form action="/packages" method="GET" className="bp-search-form" role="search">
          <label htmlFor="home-search" className="sr-only">
            Search Blood packages
          </label>
          <span className="bp-search-prompt" aria-hidden="true">▸</span>
          <input
            id="home-search"
            name="q"
            type="search"
            className="bp-search-input"
            placeholder="search packages, e.g. arrow, abi, bitmap..."
            autoComplete="off"
          />
          <button type="submit" className="bp-search-btn">
            search
          </button>
        </form>

        <div className="bp-action-row">
          <Link href="/packages" className="bp-split-btn">
            <span className="bp-split-label">browse index</span>
            <span className="bp-split-count">{stats ? stats.total_packages : 0}</span>
          </Link>
          <Link href="/submit" className="bp-text-link">
            submit a repository ↗
          </Link>
        </div>

        <div className="chip-row">
          <Link href="/packages?official=true" className="chip">official</Link>
          <Link href="/packages?caps_mode=empty_restricted&ffi=false" className="chip">pure (caps: [])</Link>
          <Link href="/packages?ffi=true" className="chip">native ffi</Link>
          <Link href="/packages?caps_mode=omitted_all_local_none_fetched" className="chip">omitted caps</Link>
          <Link href="/packages?sort=updated" className="chip">recently updated</Link>
        </div>
      </section>

      <section className="bp-band" aria-label="Why bloodpkg">
        <div className="bp-rail">
          <h2 className="bp-heading">WHY BLOODPKG</h2>
          <p className="bp-rail-copy">
            focused on capability transparency and commit provenance rather than flat package counts.
          </p>
          <Link href="/docs#security" className="bp-rail-link">
            caps &amp; ffi semantics ↗
          </Link>
          <Link href="/agents" className="bp-rail-link">
            queryable by agents via mcp ↗
          </Link>
        </div>
        <div className="bp-why-grid">
          <article className="bp-why-item">
            <h3 className="bp-why-title">Caps visibility</h3>
            <p className="bp-why-copy">
              distinguishes <code>caps: []</code> (no direct host capabilities), explicit capability lists, and omitted{" "}
              <code>caps</code> — which allow all locally and none when fetched.
            </p>
          </article>
          <article className="bp-why-item">
            <h3 className="bp-why-title">Native FFI visibility</h3>
            <p className="bp-why-copy">
              flags packages declaring <code>ffi: .Some</code> native C, Obj-C, or Win32 code outside Blood&apos;s
              capability sandbox, including when paired with <code>caps: []</code>.
            </p>
          </article>
          <article className="bp-why-item">
            <h3 className="bp-why-title">Commit SHA provenance</h3>
            <p className="bp-why-copy">
              resolves Git tags to 40-char commit SHAs, surfaces SHA-pinned install commands, and logs moved tags in
              the <a href="/security/feed.xml" className="bp-text-link">security feed</a>.
            </p>
          </article>
        </div>
      </section>

      <section className="bp-band" aria-label="Registry statistics">
        <div className="bp-rail">
          <h2 className="bp-heading">INDEX</h2>
          <p className="bp-rail-copy">
            keyed by canonical git coordinate, never flat names. tags resolve to 40-char commit shas.
          </p>
        </div>
        <div className="stats-strip">
          <div className="stat-item">
            <div className="stat-value">{stats ? stats.total_packages : "—"}</div>
            <div className="stat-label">indexed packages</div>
          </div>
          <div className="stat-item">
            <div className="stat-value">{stats ? stats.official_packages : "—"}</div>
            <div className="stat-label">official</div>
          </div>
          <div className="stat-item">
            <div className="stat-value">{stats ? stats.pure_packages : "—"}</div>
            <div className="stat-label">pure (no ffi)</div>
          </div>
          <div className="stat-item">
            <div className="stat-value">{stats ? stats.ffi_packages : "—"}</div>
            <div className="stat-label">native ffi</div>
          </div>
          <div className="stat-item">
            <div className="stat-value">{stats ? stats.tag_mutations : "—"}</div>
            <div className="stat-label">tag mutations</div>
          </div>
        </div>
      </section>

      <section className="bp-band bp-band-last">
        <div className="bp-rail">
          <h2 className="bp-heading">PACKAGES</h2>
          <p className="bp-rail-copy">
            first-party packages from <code>anomalyco/blood</code> and community repositories.
          </p>
          <p className="bp-cue" style={{ margin: 0 }}>
            select a package to inspect raw manifest and caps.
          </p>
          <Link href="/packages" className="bp-rail-link">
            view full index ↗
          </Link>
        </div>

        <div>
          {!recent ? (
            <div className="empty-state">
              <div className="empty-title">index temporarily unavailable</div>
              <p className="empty-copy">
                the registry api could not be reached right now. please try again shortly.
              </p>
              <Link href="/docs" className="btn btn-sm">
                view documentation →
              </Link>
            </div>
          ) : recent.items.length === 0 ? (
            <div className="empty-state">
              <div className="empty-title">no packages indexed yet</div>
              <p className="empty-copy">
                no public blood packages are listed yet. submit a github repository containing{" "}
                <code>package.blood</code> to get started.
              </p>
              <div className="empty-actions">
                <Link href="/submit" className="btn btn-primary btn-sm">
                  submit a repository ↗
                </Link>
              </div>
            </div>
          ) : (
            <div className="pkg-list">
              {recent.items.map((pkg) => (
                <PackageCard key={pkg.canonical_coord} pkg={pkg} />
              ))}
            </div>
          )}
        </div>
      </section>
    </div>
  );
}
