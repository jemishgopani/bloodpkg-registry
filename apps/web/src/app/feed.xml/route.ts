import { fetchPackages, packageHref } from "@/lib/api";
import { renderAtomFeed } from "@/lib/atom";
import { buildCapsSummaryText, SITE_URL } from "@/lib/seo";

export const dynamic = "force-dynamic";

export async function GET() {
  const data = await fetchPackages({ sort: "updated", limit: "50" });
  const items = data?.items ?? [];
  const entries = items.map((pkg) => {
    const href = `${SITE_URL}${packageHref(pkg)}`;
    const caps = buildCapsSummaryText(pkg.latest_caps_mode, pkg.latest_caps, pkg.latest_has_ffi);
    const desc = pkg.description ? pkg.description.replace(/`([^`]+)`/g, "$1") : "";
    const updated = pkg.last_commit_at ? new Date(pkg.last_commit_at).toISOString() : new Date(0).toISOString();
    return {
      id: `${href}#${pkg.latest_sha || pkg.latest_ref || "head"}`,
      title: `${pkg.manifest_name} (${pkg.canonical_coord}) — ${pkg.latest_ref || "HEAD"}`,
      href,
      updated,
      summary: desc ? `${desc} | ${caps}` : caps,
    };
  });

  const latestUpdated = entries[0]?.updated ?? new Date().toISOString();
  const xml = renderAtomFeed({
    title: "bloodpkg — Recently updated Blood packages",
    subtitle: "Latest packages indexed on bloodpkg.com with declared caps and native FFI summaries.",
    selfUrl: `${SITE_URL}/feed.xml`,
    alternateUrl: `${SITE_URL}/packages`,
    updated: latestUpdated,
    entries,
  });

  return new Response(xml, {
    status: 200,
    headers: {
      "Content-Type": "application/atom+xml; charset=utf-8",
      "Cache-Control": "public, max-age=300, stale-while-revalidate=900",
    },
  });
}
