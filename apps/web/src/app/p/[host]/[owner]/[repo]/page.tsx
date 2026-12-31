import type { Metadata } from "next";
import Link from "next/link";
import { notFound } from "next/navigation";
import { CopySHAButton } from "@/components/CopySHAButton";
import { InstallTabs } from "@/components/InstallTabs";
import { PackageDetailClient } from "@/components/PackageDetailClient";
import { ReportDialog } from "@/components/ReportDialog";
import { CapsModeBadge, TrustFlagBadge } from "@/components/TrustBadges";
import {
  fetchDependents,
  fetchPackageDetail,
  fetchVersions,
  formatRelativeDate,
  packageHref,
  safeExternalHref,
} from "@/lib/api";
import { buildCapsSummaryText, buildPageMetadata, serializeJsonLd, SITE_URL, truncateDescription } from "@/lib/seo";

export const dynamic = "force-dynamic";

export async function generateMetadata({
  params,
  searchParams,
}: {
  params: Promise<{ host: string; owner: string; repo: string }>;
  searchParams: Promise<{ subpath?: string }>;
}): Promise<Metadata> {
  const { host, owner, repo } = await params;
  const { subpath } = await searchParams;
  const pkg = await fetchPackageDetail(host, owner, repo, subpath);
  if (!pkg) {
    return {
      title: { absolute: "Package not found - bloodpkg" },
      description: "The requested Blood package is not currently indexed on bloodpkg.",
      robots: { index: false, follow: true },
    };
  }
  const capsSummary = buildCapsSummaryText(pkg.latest_caps_mode, pkg.latest_caps, pkg.latest_has_ffi);
  const cleanDesc = pkg.description ? pkg.description.replace(/`([^`]+)`/g, "$1") : "";
  const description = truncateDescription(
    cleanDesc
      ? `${cleanDesc} (${pkg.canonical_coord}). ${capsSummary}`
      : `${pkg.manifest_name} (${pkg.canonical_coord}) Blood package. ${capsSummary}`,
  );
  const ogParams = new URLSearchParams({
    host: pkg.source_host,
    owner: pkg.owner,
    repo: pkg.repo,
  });
  if (pkg.subpath) ogParams.set("subpath", pkg.subpath);
  return buildPageMetadata({
    title: `${pkg.manifest_name} - Blood package - bloodpkg`,
    description,
    path: packageHref(pkg),
    type: "article",
    imagePath: `/og?${ogParams.toString()}`,
  });
}

export default async function PackageDetailPage({
  params,
  searchParams,
}: {
  params: Promise<{ host: string; owner: string; repo: string }>;
  searchParams: Promise<{ subpath?: string }>;
}) {
  const { host, owner, repo } = await params;
  const { subpath } = await searchParams;

  const [pkg, versionsData, depsData] = await Promise.all([
    fetchPackageDetail(host, owner, repo, subpath),
    fetchVersions(host, owner, repo, subpath),
    fetchDependents(host, owner, repo, subpath),
  ]);

  if (!pkg) notFound();

  const sourceHref = safeExternalHref(
    pkg.subpath
      ? `${pkg.repo_url}/tree/${pkg.latest_sha || pkg.default_branch}/${pkg.subpath}`
      : `${pkg.repo_url}/tree/${pkg.latest_sha || pkg.default_branch}`,
  );
  const homeHref = safeExternalHref(pkg.homepage_url);
  const canonicalUrl = `${SITE_URL}${packageHref(pkg)}`;
  const jsonLd: Record<string, unknown> = {
    "@context": "https://schema.org",
    "@type": "SoftwareSourceCode",
    name: pkg.manifest_name,
    alternateName: pkg.canonical_coord,
    description: pkg.description
      ? pkg.description.replace(/`([^`]+)`/g, "$1")
      : `${pkg.manifest_name} (${pkg.canonical_coord}) Blood package.`,
    url: canonicalUrl,
    codeRepository: pkg.repo_url,
    programmingLanguage: "Blood",
    isAccessibleForFree: true,
    keywords: [
      "Blood",
      "package.blood",
      pkg.is_official ? "official" : "community",
      pkg.latest_has_ffi ? "native-ffi" : "no-ffi",
      ...pkg.latest_caps.map((c) => `.${c}`),
    ].join(", "),
  };
  if (pkg.license_spdx) jsonLd.license = pkg.license_spdx;
  if (pkg.latest_ref) jsonLd.version = pkg.latest_ref;
  if (pkg.last_commit_at) jsonLd.dateModified = pkg.last_commit_at;
  const mutations = versionsData?.tag_mutations ?? pkg.tag_mutations ?? [];
  const hasTagMutation = mutations.length > 0 || pkg.trust_flags.some((f) => f.code === "tag_mutated");
  const capsSummaryText = buildCapsSummaryText(pkg.latest_caps_mode, pkg.latest_caps, pkg.latest_has_ffi);
  const relatedFilterHref = pkg.latest_has_ffi
    ? "/packages?ffi=true"
    : pkg.latest_caps_mode === "empty_restricted"
      ? "/packages?caps_mode=empty_restricted&ffi=false"
      : pkg.latest_caps.length > 0
        ? `/packages?cap=${encodeURIComponent(pkg.latest_caps[0])}`
        : pkg.is_official
          ? "/packages?official=true"
          : "/packages";
  const relatedFilterLabel = pkg.latest_has_ffi
    ? "similar ffi packages"
    : pkg.latest_caps_mode === "empty_restricted"
      ? "more pure packages"
      : pkg.latest_caps.length > 0
        ? `more .${pkg.latest_caps[0]} packages`
        : pkg.is_official
          ? "more official packages"
          : "browse packages";

  return (
    <div style={{ paddingBlockStart: "2rem" }}>
      <script
        type="application/ld+json"
        dangerouslySetInnerHTML={{ __html: serializeJsonLd(jsonLd) }}
      />
      <nav aria-label="Breadcrumb" className="small dim" style={{ marginBlockEnd: "1.65rem" }}>
        <Link href="/packages" className="muted">packages</Link>
        <span style={{ marginInline: "0.45rem" }}>/</span>
        <span className="mono">{pkg.canonical_coord}</span>
      </nav>

      <div className="detail-grid">
        <div className="stack-lg">
          <div className="stack" style={{ gap: "0.55rem" }}>
            <h1 className="detail-title">{pkg.manifest_name}</h1>
            <div className="detail-coord">{pkg.canonical_coord}</div>
            <div className="detail-badges">
              {pkg.is_official && <span className="bp-stamp">official</span>}
              {pkg.is_archived && <span className="bp-stamp bp-stamp-warn">archived</span>}
              <CapsModeBadge mode={pkg.latest_caps_mode} hasFFI={pkg.latest_has_ffi} />
              {pkg.trust_flags.map((f) => (
                <TrustFlagBadge key={f.code} flag={f} />
              ))}
            </div>
            {pkg.description && (
              <p style={{ margin: "0.5rem 0 0", maxInlineSize: "66ch", color: "var(--bp-ink)", lineHeight: 1.7 }}>
                {pkg.description.replace(/`([^`]+)`/g, "$1")}
              </p>
            )}
            <section className="detail-prov-panel" aria-label="Provenance summary">
              <div className="detail-prov-head">
                <h2 className="detail-prov-title">provenance summary</h2>
                <span className="small dim">
                  {hasTagMutation ? "tag mutation recorded" : "resolved from public git"}
                </span>
              </div>

              <div className="detail-prov-sha-row">
                <span className="detail-prov-k">exact commit sha</span>
                <div className="detail-prov-sha-val">
                  {pkg.latest_sha ? (
                    <>
                      <code className="detail-prov-sha">{pkg.latest_sha}</code>
                      <CopySHAButton sha={pkg.latest_sha} showShortSHA={false} />
                    </>
                  ) : (
                    <span className="dim">unresolved</span>
                  )}
                </div>
              </div>

              <div className="detail-prov-grid">
                <div className="detail-prov-cell">
                  <span className="detail-prov-k">latest ref / tag</span>
                  <div className="detail-prov-v mono">
                    <span>{pkg.latest_ref || pkg.default_branch || "—"}</span>
                    {hasTagMutation && <span className="bp-stamp bp-stamp-high">tag moved</span>}
                  </div>
                </div>
                <div className="detail-prov-cell">
                  <span className="detail-prov-k">caps state</span>
                  <div className="detail-prov-v">
                    <CapsModeBadge mode={pkg.latest_caps_mode} hasFFI={pkg.latest_has_ffi} />
                  </div>
                </div>
                <div className="detail-prov-cell">
                  <span className="detail-prov-k">native ffi</span>
                  <div className="detail-prov-v">
                    <span className={pkg.latest_has_ffi ? "bp-stamp bp-stamp-warn" : "bp-stamp bp-stamp-pure"}>
                      {pkg.latest_has_ffi ? "uses native ffi" : "no ffi declared"}
                    </span>
                  </div>
                </div>
              </div>

              <p className="detail-prov-summary-line">
                caps summary: {capsSummaryText}{" "}
                <Link href="/docs#security" className="bp-text-link">caps &amp; ffi guide</Link>
                <span className="dim" aria-hidden="true"> · </span>
                <Link href={relatedFilterHref} className="muted">{relatedFilterLabel}</Link>
              </p>

              <div className="detail-prov-foot">
                <span className="small dim">
                  automatically indexed from public git - review source and raw <code>package.blood</code> below before use.
                </span>
                {sourceHref && (
                  <a href={sourceHref} target="_blank" rel="noreferrer" className="bp-text-link small">
                    inspect source ↗
                  </a>
                )}
              </div>
            </section>
          </div>

          <PackageDetailClient
            pkg={pkg}
            versions={versionsData?.versions ?? []}
            mutations={mutations}
            dependents={depsData?.dependents ?? []}
          />
        </div>

        <aside className="detail-side">
          <section className="install-card" aria-label="Install package">
            <div className="install-card-head">
              <h2 className="side-label">install</h2>
              <span className="bp-stamp bp-stamp-soft">sha-pinned default</span>
            </div>
            <InstallTabs
              shaCommand={pkg.install_sha}
              tagCommand={pkg.install_tag}
              isOfficial={pkg.is_official}
            />
            <p className="bp-cue" style={{ margin: 0, fontSize: "0.78rem", lineHeight: 1.55 }}>
              automatically indexed. review source, caps, and ffi before use.
            </p>
          </section>

          <section className="side-block" aria-label="Provenance">
            <h2 className="side-label">provenance</h2>
            <div className="meta-kv">
              <div className="meta-row">
                <span className="meta-k">stars</span>
                <span className="meta-v">{pkg.stars.toLocaleString()}</span>
              </div>
              <div className="meta-row">
                <span className="meta-k">forks</span>
                <span className="meta-v">{pkg.forks.toLocaleString()}</span>
              </div>
              <div className="meta-row">
                <span className="meta-k">latest ref</span>
                <span className="meta-v mono">{pkg.latest_ref || "—"}</span>
              </div>
              <div className="meta-row">
                <span className="meta-k">commit sha</span>
                <span className="meta-v">
                  {pkg.latest_sha ? <CopySHAButton sha={pkg.latest_sha} /> : "—"}
                </span>
              </div>
              <div className="meta-row">
                <span className="meta-k">last commit</span>
                <span className="meta-v">{formatRelativeDate(pkg.last_commit_at)}</span>
              </div>
              {pkg.last_checked_at && (
                <div className="meta-row">
                  <span className="meta-k">last checked</span>
                  <span className="meta-v">{formatRelativeDate(pkg.last_checked_at)}</span>
                </div>
              )}
              <div className="meta-row">
                <span className="meta-k">repo created</span>
                <span className="meta-v">{pkg.repo_created_at ? pkg.repo_created_at.slice(0, 10) : "—"}</span>
              </div>
              <div className="meta-row">
                <span className="meta-k">license</span>
                <span className="meta-v">{pkg.license_spdx || "not detected"}</span>
              </div>
              <div className="meta-row">
                <span className="meta-k">source</span>
                <span className="meta-v">{pkg.discovery_source}</span>
              </div>
            </div>
            <div className="stack" style={{ gap: "0.45rem" }}>
              {sourceHref && (
                <a href={sourceHref} target="_blank" rel="noreferrer" className="side-link">
                  <span>view exact source on github</span>
                  <span aria-hidden="true">↗</span>
                </a>
              )}
              {homeHref && (
                <a href={homeHref} target="_blank" rel="noreferrer" className="side-link">
                  <span>homepage</span>
                  <span aria-hidden="true">↗</span>
                </a>
              )}
            </div>
          </section>

          <section className="side-block" aria-label="Moderation">
            <h2 className="side-label">moderation</h2>
            <p className="small muted" style={{ margin: 0, lineHeight: 1.6 }}>
              flag a moved tag, malicious code, or misparsed manifest for review.
            </p>
            <div>
              <ReportDialog
                canonicalCoord={pkg.canonical_coord}
                versionRef={pkg.latest_ref}
                commitSHA={pkg.latest_sha}
              />
            </div>
          </section>
        </aside>
      </div>
    </div>
  );
}
