import type { Metadata } from "next";
import type { CapsMode } from "./api";

export const SITE_URL = (process.env.NEXT_PUBLIC_SITE_URL || "https://bloodpkg.com").replace(/\/+$/, "");
export const SITE_NAME = "bloodpkg";

export const DEFAULT_TITLE = "bloodpkg — Package index for Blood";
export const DEFAULT_DESCRIPTION =
  "Unofficial community package index for the Blood programming language. Inspect package.blood manifests, capabilities (caps), native FFI status, and SHA-pinned commit provenance.";

export const ATOM_FEED_ALTERNATES = {
  "application/atom+xml": [
    { url: "/feed.xml", title: "bloodpkg — Recently updated Blood packages" },
    { url: "/security/feed.xml", title: "bloodpkg — Tag mutation security feed" },
  ],
};

export function buildPageMetadata({
  title,
  description,
  path,
  type = "website",
  imagePath = "/og",
}: {
  title: string;
  description: string;
  path: string;
  type?: "website" | "article";
  imagePath?: string;
}): Metadata {
  return {
    title: { absolute: title },
    description,
    alternates: {
      canonical: path,
      types: ATOM_FEED_ALTERNATES,
    },
    openGraph: {
      title,
      description,
      url: path,
      siteName: SITE_NAME,
      type,
      images: [
        {
          url: imagePath,
          width: 1200,
          height: 630,
          alt: title,
        },
      ],
    },
    twitter: {
      card: "summary_large_image",
      title,
      description,
      images: [imagePath],
    },
  };
}

export function serializeJsonLd(data: unknown): string {
  return JSON.stringify(data).replace(/</g, "\\u003c");
}

export function buildCapsSummaryText(
  mode: CapsMode,
  caps: string[],
  hasFFI: boolean,
): string {
  const ffiSuffix = hasFFI
    ? " compiles native FFI code outside Blood's capability sandbox."
    : " no native FFI.";
  switch (mode) {
    case "empty_restricted":
      return hasFFI
        ? `declares caps: [] (no direct Blood host capabilities), yet${ffiSuffix}`
        : "pure — declares caps: [] (no direct Blood host capabilities) and no native FFI.";
    case "explicit_list": {
      const capList = caps.length > 0 ? caps.map((c) => `.${c}`).join(", ") : "none listed";
      return `explicit caps (${capList});${ffiSuffix}`;
    }
    case "omitted_all_local_none_fetched":
      return `caps omitted (allows all host capabilities locally, none when fetched as a dependency);${ffiSuffix}`;
    case "parse_failed":
      return `manifest parse failed — inspect package.blood directly;${ffiSuffix}`;
  }
}

export function truncateDescription(text: string, maxLen = 158): string {
  const normalized = text.replace(/\s+/g, " ").trim();
  if (normalized.length <= maxLen) return normalized;
  const sliced = normalized.slice(0, maxLen - 1);
  const lastSpace = sliced.lastIndexOf(" ");
  return `${(lastSpace > 100 ? sliced.slice(0, lastSpace) : sliced).trimEnd()}…`;
}
