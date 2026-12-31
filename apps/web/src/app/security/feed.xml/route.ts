import { fetchRecentMutations, packageHref } from "@/lib/api";
import { renderAtomFeed } from "@/lib/atom";
import { SITE_URL } from "@/lib/seo";

export const dynamic = "force-dynamic";

export async function GET() {
  const mutations = await fetchRecentMutations(50);
  const entries = mutations.map((m) => {
    const href = `${SITE_URL}${packageHref(m)}`;
    return {
      id: `${SITE_URL}/security/feed.xml#${m.id}`,
      title: `Tag moved: ${m.canonical_coord} (${m.git_ref})`,
      href,
      updated: new Date(m.detected_at).toISOString(),
      summary: `Git ref ${m.git_ref} on ${m.canonical_coord} moved from ${m.previous_sha.slice(0, 12)} to ${m.new_sha.slice(0, 12)}. Inspect the diff before upgrading.`,
    };
  });

  const latestUpdated = entries[0]?.updated ?? new Date().toISOString();
  const xml = renderAtomFeed({
    title: "bloodpkg - Tag mutation security feed",
    subtitle: "Alerts when a previously indexed Blood package Git tag resolves to a different commit SHA.",
    selfUrl: `${SITE_URL}/security/feed.xml`,
    alternateUrl: `${SITE_URL}/docs#security`,
    updated: latestUpdated,
    entries,
  });

  return new Response(xml, {
    status: 200,
    headers: {
      "Content-Type": "application/atom+xml; charset=utf-8",
      "Cache-Control": "public, max-age=180, stale-while-revalidate=600",
    },
  });
}
