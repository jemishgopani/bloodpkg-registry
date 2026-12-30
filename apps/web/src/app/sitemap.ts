import type { MetadataRoute } from "next";
import { fetchPackages, packageHref } from "@/lib/api";

export const dynamic = "force-dynamic";

export default async function sitemap(): Promise<MetadataRoute.Sitemap> {
  const site = (process.env.NEXT_PUBLIC_SITE_URL || "https://bloodpkg.com").replace(/\/+$/, "");
  const entries: MetadataRoute.Sitemap = [
    { url: `${site}/`, changeFrequency: "daily", priority: 1.0 },
    { url: `${site}/packages`, changeFrequency: "hourly", priority: 0.9 },
    { url: `${site}/submit`, changeFrequency: "monthly", priority: 0.5 },
    { url: `${site}/docs`, changeFrequency: "weekly", priority: 0.6 },
  ];

  const data = await fetchPackages({ limit: "100", sort: "stars" });
  if (data) {
    for (const pkg of data.items) {
      entries.push({
        url: `${site}${packageHref(pkg)}`,
        lastModified: pkg.last_commit_at ? new Date(pkg.last_commit_at) : undefined,
        changeFrequency: "weekly",
        priority: 0.7,
      });
    }
  }
  return entries;
}
