import type { MetadataRoute } from "next";

export default function robots(): MetadataRoute.Robots {
  const site = (process.env.NEXT_PUBLIC_SITE_URL || "https://bloodpkg.com").replace(/\/+$/, "");
  return {
    rules: {
      userAgent: "*",
      allow: "/",
      disallow: ["/v1/", "/admin", "/api/"],
    },
    sitemap: `${site}/sitemap.xml`,
  };
}
