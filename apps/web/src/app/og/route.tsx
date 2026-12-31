import { ImageResponse } from "next/og";
import { NextRequest } from "next/server";
import { fetchPackageDetail, fetchStats } from "@/lib/api";

export const dynamic = "force-dynamic";

const SIZE = { width: 1200, height: 630 };

export async function GET(req: NextRequest) {
  const sp = req.nextUrl.searchParams;
  const host = (sp.get("host") || "").trim();
  const owner = (sp.get("owner") || "").trim();
  const repo = (sp.get("repo") || "").trim();
  const subpath = (sp.get("subpath") || "").trim();

  if (host && owner && repo) {
    const pkg = await fetchPackageDetail(host, owner, repo, subpath || undefined);
    if (pkg) {
      const cleanDesc = (pkg.description || "Inspect package.blood manifest, declared caps, native FFI status, and SHA-pinned install command.")
        .replace(/`([^`]+)`/g, "$1")
        .replace(/\s+/g, " ")
        .trim();
      const desc = cleanDesc.length > 165 ? `${cleanDesc.slice(0, 164).trimEnd()}…` : cleanDesc;
      const capsBadge =
        pkg.latest_caps_mode === "empty_restricted" && pkg.latest_has_ffi
          ? "CAPS:[] + FFI"
          : pkg.latest_caps_mode === "empty_restricted"
            ? "PURE (CAPS:[])"
            : pkg.latest_caps_mode === "omitted_all_local_none_fetched"
              ? "CAPS OMITTED"
              : pkg.latest_caps_mode === "parse_failed"
                ? "PARSE FAILED"
                : pkg.latest_caps.length > 0
                  ? `CAPS: ${pkg.latest_caps.slice(0, 4).map((c) => `.${c}`).join(" ")}`
                  : "EXPLICIT CAPS";
      const badgeColor =
        pkg.latest_caps_mode === "empty_restricted" && !pkg.latest_has_ffi
          ? "#8dd38f"
          : pkg.latest_has_ffi || pkg.latest_caps_mode === "parse_failed"
            ? "#ff4258"
            : "#e6b46b";

      return new ImageResponse(
        (
          <div
            style={{
              width: "100%",
              height: "100%",
              display: "flex",
              flexDirection: "column",
              justifyContent: "space-between",
              backgroundColor: "#090909",
              borderTop: "8px solid #ff4258",
              padding: "58px 68px",
              color: "#eceae6",
              fontFamily: "sans-serif",
            }}
          >
            <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center" }}>
              <div style={{ display: "flex", alignItems: "center", gap: "14px" }}>
                <div
                  style={{
                    width: "18px",
                    height: "24px",
                    backgroundColor: "#ff4258",
                    borderRadius: "2px",
                  }}
                />
                <span style={{ fontSize: "28px", fontWeight: 700, letterSpacing: "0.14em", color: "#ff4258" }}>
                  BLOODPKG
                </span>
                <span style={{ fontSize: "20px", color: "#6e6a64", letterSpacing: "0.06em" }}>
                  / package
                </span>
              </div>
              <div style={{ display: "flex", gap: "12px", alignItems: "center" }}>
                {pkg.is_official && (
                  <span
                    style={{
                      fontSize: "16px",
                      fontWeight: 700,
                      letterSpacing: "0.08em",
                      color: "#ff4258",
                      border: "1.5px solid #ff4258",
                      padding: "6px 12px",
                    }}
                  >
                    OFFICIAL
                  </span>
                )}
                <span
                  style={{
                    fontSize: "16px",
                    fontWeight: 700,
                    letterSpacing: "0.08em",
                    color: badgeColor,
                    border: `1.5px solid ${badgeColor}`,
                    padding: "6px 12px",
                  }}
                >
                  {capsBadge}
                </span>
              </div>
            </div>

            <div style={{ display: "flex", flexDirection: "column", gap: "16px" }}>
              <div style={{ fontSize: "76px", fontWeight: 700, lineHeight: 1.04, color: "#ffffff", letterSpacing: "-0.02em" }}>
                {pkg.manifest_name}
              </div>
              <div style={{ fontSize: "24px", color: "#a5a098" }}>{pkg.canonical_coord}</div>
              <div style={{ fontSize: "26px", lineHeight: 1.45, color: "#d6d2cb", marginTop: "8px", maxWidth: "1000px" }}>
                {desc}
              </div>
            </div>

            <div
              style={{
                display: "flex",
                justifyContent: "space-between",
                alignItems: "center",
                borderTop: "1px solid #2a2826",
                paddingTop: "24px",
                fontSize: "22px",
                color: "#8c8882",
              }}
            >
              <div style={{ display: "flex", gap: "36px" }}>
                <span style={{ color: "#e6d2a2" }}>★ {pkg.stars.toLocaleString()}</span>
                <span>{pkg.latest_ref || "HEAD"}</span>
                {pkg.latest_sha ? <span>{pkg.latest_sha.slice(0, 12)}</span> : null}
                {pkg.license_spdx ? <span>{pkg.license_spdx}</span> : null}
              </div>
              <span style={{ color: "#6e6a64" }}>bloodpkg.com</span>
            </div>
          </div>
        ),
        {
          ...SIZE,
          headers: {
            "Cache-Control": "public, max-age=3600, s-maxage=86400, stale-while-revalidate=604800",
          },
        },
      );
    }
  }

  const stats = await fetchStats();
  const totalText = stats ? `${stats.total_packages.toLocaleString()} indexed packages` : "unofficial community index";

  return new ImageResponse(
    (
      <div
        style={{
          width: "100%",
          height: "100%",
          display: "flex",
          flexDirection: "column",
          justifyContent: "space-between",
          backgroundColor: "#090909",
          borderTop: "8px solid #ff4258",
          padding: "64px 72px",
          color: "#eceae6",
          fontFamily: "sans-serif",
        }}
      >
        <div style={{ display: "flex", justifyContent: "space-between", alignItems: "center" }}>
          <span style={{ fontSize: "22px", letterSpacing: "0.14em", color: "#8c8882" }}>
            EXPERIMENTAL · INDEX ONLY
          </span>
          <span style={{ fontSize: "22px", color: "#e6d2a2" }}>{totalText}</span>
        </div>

        <div style={{ display: "flex", flexDirection: "column", gap: "20px" }}>
          <div style={{ fontSize: "112px", fontWeight: 700, letterSpacing: "0.04em", lineHeight: 0.96, color: "#ff4258" }}>
            BLOODPKG
          </div>
          <div style={{ fontSize: "34px", lineHeight: 1.35, color: "#eceae6", maxWidth: "920px" }}>
            Package index for the Blood programming language - inspect package.blood, caps, native FFI, and commit SHA provenance.
          </div>
        </div>

        <div
          style={{
            display: "flex",
            justifyContent: "space-between",
            alignItems: "center",
            borderTop: "1px solid #2a2826",
            paddingTop: "24px",
            fontSize: "22px",
            color: "#8c8882",
          }}
        >
          <span>github:owner/repo · sha-pinned installs</span>
          <span style={{ color: "#ff4258" }}>bloodpkg.com</span>
        </div>
      </div>
    ),
    {
      ...SIZE,
      headers: {
        "Cache-Control": "public, max-age=3600, s-maxage=86400, stale-while-revalidate=604800",
      },
    },
  );
}
