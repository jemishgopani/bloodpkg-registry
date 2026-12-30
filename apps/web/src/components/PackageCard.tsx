import Link from "next/link";
import { formatRelativeDate, packageHref, type PackageSummary } from "@/lib/api";
import { CapsModeBadge } from "./TrustBadges";

export function PackageCard({ pkg }: { pkg: PackageSummary }) {
  const tagMoved = pkg.trust_flags.some((f) => f.code === "tag_mutated");
  return (
    <Link href={packageHref(pkg)} className="pkg-row">
      <div className="pkg-row-main">
        <div className="pkg-row-head">
          <span className="pkg-row-name">{pkg.manifest_name}</span>
          {pkg.is_official && <span className="bp-stamp">official</span>}
          <CapsModeBadge mode={pkg.latest_caps_mode} hasFFI={pkg.latest_has_ffi} />
          {pkg.latest_has_ffi && pkg.latest_caps_mode !== "empty_restricted" && (
            <span className="bp-stamp bp-stamp-warn">ffi</span>
          )}
          {tagMoved && <span className="bp-stamp bp-stamp-high">tag moved</span>}
        </div>
        <div className="pkg-row-coord">{pkg.canonical_coord}</div>
        <p className="pkg-row-desc">
          {pkg.description
            ? pkg.description.replace(/`([^`]+)`/g, "$1")
            : "no description declared in package.blood or repository metadata."}
        </p>
        {pkg.latest_caps.length > 0 && (
          <div className="badge-row">
            {pkg.latest_caps.slice(0, 5).map((c) => (
              <span key={c} className="bp-stamp bp-stamp-cap">
                .{c}
              </span>
            ))}
            {pkg.latest_caps.length > 5 && (
              <span className="dim small">+{pkg.latest_caps.length - 5}</span>
            )}
          </div>
        )}
      </div>

      <div className="pkg-row-meta">
        <span className="pkg-row-stars">★ {pkg.stars.toLocaleString()}</span>
        <span>{pkg.latest_ref || "HEAD"}</span>
        <span>{formatRelativeDate(pkg.last_commit_at)}</span>
        {pkg.license_spdx && <span>{pkg.license_spdx}</span>}
      </div>
    </Link>
  );
}
