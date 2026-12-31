import type { MetadataRoute } from "next";
import { coordToPackageHref, fetchIndexSnapshot, fetchPackages, packageHref } from "@/lib/api";
import { SITE_URL } from "@/lib/seo";

export const dynamic = "force-dynamic";

export default async function sitemap(): Promise<MetadataRoute.Sitemap> {
  const entries: MetadataRoute.Sitemap = [
    { url: `${SITE_URL}/`, changeFrequency: "daily", priority: 1.0 },
    { url: `${SITE_URL}/packages`, changeFrequency: "hourly", priority: 0.9 },
    { url: `${SITE_URL}/agents`, changeFrequency: "weekly", priority: 0.6 },
    { url: `${SITE_URL}/docs`, changeFrequency: "weekly", priority: 0.6 },
    { url: `${SITE_URL}/submit`, changeFrequency: "monthly", priority: 0.5 },
  ];

  const seen = new Set<string>(entries.map((e) => e.url));

  const snapshot = await fetchIndexSnapshot();
  if (snapshot && snapshot.packages.length > 0) {
    for (const pkg of snapshot.packages) {
      const href = coordToPackageHref(pkg.coord);
      if (!href) continue;
      const url = `${SITE_URL}${href}`;
      if (seen.has(url)) continue;
      seen.add(url);
      entries.push({
        url,
        changeFrequency: "weekly",
        priority: pkg.official ? 0.8 : 0.7,
      });
    }
    return entries;
  }

  // Fallback to top 100 packages if /v1/index.json is temporarily unavailable.
  const data = await fetchPackages({ limit: "100", sort: "stars" });
  if (data) {
    for (const pkg of data.items) {
      const url = `${SITE_URL}${packageHref(pkg)}`;
      if (seen.has(url)) continue;
      seen.add(url);
      entries.push({
        url,
        lastModified: pkg.last_commit_at ? new Date(pkg.last_commit_at) : undefined,
        changeFrequency: "weekly",
        priority: pkg.is_official ? 0.8 : 0.7,
      });
    }
  }
  return entries;
}
