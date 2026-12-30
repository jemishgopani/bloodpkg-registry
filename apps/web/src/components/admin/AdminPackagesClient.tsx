"use client";

import Link from "next/link";
import { useState } from "react";
import type { AdminPackageSummary } from "@/lib/admin";
import { packageHref } from "@/lib/api";
import { ConfirmDialog } from "./ConfirmDialog";

const PAGE_SIZE = 50;

export interface AdminPackageStats {
  total: number;
  visible: number;
  hidden: number;
  official: number | null;
  community: number | null;
}

export function AdminPackagesClient({
  initialItems,
  initialTotal,
  initialStats,
}: {
  initialItems: AdminPackageSummary[];
  initialTotal: number;
  initialStats: AdminPackageStats;
}) {
  const [items, setItems] = useState(initialItems);
  const [total, setTotal] = useState(initialTotal);
  const [stats, setStats] = useState(initialStats);
  const [q, setQ] = useState("");
  const [appliedQ, setAppliedQ] = useState("");
  const [visibility, setVisibility] = useState("all");
  const [origin, setOrigin] = useState("all");
  const [offset, setOffset] = useState(0);
  const [loading, setLoading] = useState(false);
  const [busyId, setBusyId] = useState<string | null>(null);
  const [hideTarget, setHideTarget] = useState<AdminPackageSummary | null>(null);
  const [feedback, setFeedback] = useState<{ kind: "ok" | "err"; text: string } | null>(null);

  const hasFilters = appliedQ.trim() !== "" || visibility !== "all" || origin !== "all";
  const draftHasFilters = q.trim() !== "" || visibility !== "all" || origin !== "all";

  const load = async (
    nextOffset: number,
    overrides?: { q?: string; visibility?: string; origin?: string },
  ) => {
    const queryVal = overrides?.q ?? q;
    const visVal = overrides?.visibility ?? visibility;
    const origVal = overrides?.origin ?? origin;

    setLoading(true);
    setFeedback(null);
    const sp = new URLSearchParams({
      q: queryVal,
      visibility: visVal,
      origin: origVal,
      limit: String(PAGE_SIZE),
      offset: String(nextOffset),
    });
    try {
      const res = await fetch(`/api/admin/packages?${sp.toString()}`, { cache: "no-store" });
      const data = await res.json().catch(() => null);
      if (!res.ok) {
        setFeedback({ kind: "err", text: data?.error?.message || "failed to load packages" });
        return;
      }
      setItems(data?.items ?? []);
      setTotal(data?.total ?? 0);
      setOffset(nextOffset);
      setAppliedQ(queryVal);
    } catch {
      setFeedback({ kind: "err", text: "could not reach admin api" });
    } finally {
      setLoading(false);
    }
  };

  const onSearchSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    void load(0);
  };

  const onReset = () => {
    setQ("");
    setVisibility("all");
    setOrigin("all");
    void load(0, { q: "", visibility: "all", origin: "all" });
  };

  const toggleVisibility = async (pkg: AdminPackageSummary, isHidden: boolean) => {
    setBusyId(pkg.id);
    setFeedback(null);
    try {
      const res = await fetch(`/api/admin/packages/${encodeURIComponent(pkg.id)}/visibility`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ is_hidden: isHidden }),
      });
      const data = await res.json().catch(() => null);
      if (!res.ok) {
        setFeedback({ kind: "err", text: data?.error?.message || "failed to update visibility" });
        return;
      }
      setItems((prev) => prev.map((it) => (it.id === pkg.id ? { ...it, is_hidden: isHidden } : it)));
      if (pkg.is_hidden !== isHidden) {
        const delta = isHidden ? 1 : -1;
        setStats((prev) => ({
          ...prev,
          visible: Math.max(0, prev.visible - delta),
          hidden: Math.max(0, prev.hidden + delta),
          official:
            prev.official !== null && pkg.is_official
              ? Math.max(0, prev.official - delta)
              : prev.official,
          community:
            prev.community !== null && !pkg.is_official
              ? Math.max(0, prev.community - delta)
              : prev.community,
        }));
      }
      setFeedback({
        kind: "ok",
        text: isHidden ? `hidden ${pkg.canonical_coord} from public index.` : `restored ${pkg.canonical_coord} to public index.`,
      });
      setHideTarget(null);
    } catch {
      setFeedback({ kind: "err", text: "failed to update package visibility" });
    } finally {
      setBusyId(null);
    }
  };

  const officialShare =
    stats.official !== null && stats.community !== null && stats.official + stats.community > 0
      ? Math.round((stats.official / (stats.official + stats.community)) * 100)
      : null;

  const rangeStart = total === 0 ? 0 : offset + 1;
  const rangeEnd = Math.min(total, offset + items.length);
  const canPrev = offset > 0 && !loading;
  const canNext = offset + items.length < total && !loading;

  return (
    <div className="admin-section">
      {/* Top KPI Stats Row */}
      <section className="admin-kpi-grid" aria-label="Package inventory summary">
        <div className="admin-kpi-card">
          <div className="admin-kpi-label">total packages</div>
          <div className="admin-kpi-value">{stats.total.toLocaleString()}</div>
          <div className="admin-kpi-sub">indexed in registry</div>
        </div>

        <div className="admin-kpi-card">
          <div className="admin-kpi-label">visible</div>
          <div className="admin-kpi-value admin-kpi-ok">{stats.visible.toLocaleString()}</div>
          <div className="admin-kpi-sub">live in public index</div>
        </div>

        <div className="admin-kpi-card">
          <div className="admin-kpi-label">hidden</div>
          <div className={stats.hidden > 0 ? "admin-kpi-value admin-kpi-accent" : "admin-kpi-value"}>
            {stats.hidden.toLocaleString()}
          </div>
          <div className="admin-kpi-sub">delisted from search</div>
        </div>

        <div className="admin-kpi-card">
          <div className="admin-kpi-label">community / official</div>
          <div className="admin-kpi-value admin-kpi-split">
            {stats.community !== null && stats.official !== null ? (
              <>
                <span>{stats.community.toLocaleString()}</span>
                <span className="admin-kpi-sep">/</span>
                <span className="admin-kpi-muted-num">{stats.official.toLocaleString()}</span>
              </>
            ) : (
              "—"
            )}
          </div>
          {officialShare !== null ? (
            <div className="admin-origin-bar-wrap">
              <div className="admin-origin-bar" aria-hidden="true">
                <span className="admin-origin-bar-official" style={{ inlineSize: `${officialShare}%` }} />
              </div>
              <span className="admin-kpi-sub">{officialShare}% official (visible)</span>
            </div>
          ) : (
            <div className="admin-kpi-sub">visible origin split</div>
          )}
        </div>
      </section>

      {/* Main Content Panel: Toolbar + Table + Footer */}
      <section className="admin-panel" aria-label="Packages management panel">
        <form onSubmit={onSearchSubmit} className="admin-toolbar" role="search">
          <div className="admin-search-box">
            <svg
              className="admin-search-icon"
              viewBox="0 0 16 16"
              fill="none"
              stroke="currentColor"
              strokeWidth="1.5"
              aria-hidden="true"
            >
              <circle cx="7" cy="7" r="4.5" />
              <path d="M10.5 10.5L14 14" strokeLinecap="round" />
            </svg>
            <input
              type="search"
              className="admin-search-input"
              aria-label="Search packages"
              placeholder="search name, owner, repo, or coordinate..."
              value={q}
              onChange={(e) => setQ(e.target.value)}
            />
          </div>

          <div className="admin-toolbar-controls">
            <select
              className="select admin-toolbar-select"
              aria-label="Visibility filter"
              value={visibility}
              onChange={(e) => {
                setVisibility(e.target.value);
                void load(0, { visibility: e.target.value });
              }}
            >
              <option value="all">visibility: all</option>
              <option value="visible">visibility: visible</option>
              <option value="hidden">visibility: hidden</option>
            </select>

            <select
              className="select admin-toolbar-select"
              aria-label="Origin filter"
              value={origin}
              onChange={(e) => {
                setOrigin(e.target.value);
                void load(0, { origin: e.target.value });
              }}
            >
              <option value="all">origin: all</option>
              <option value="official">origin: official</option>
              <option value="community">origin: community</option>
            </select>

            <button type="submit" className="btn btn-primary btn-sm admin-toolbar-btn" disabled={loading}>
              {loading ? "loading..." : "search"}
            </button>

            {draftHasFilters && (
              <button type="button" className="btn btn-sm admin-toolbar-btn" onClick={onReset} disabled={loading}>
                reset
              </button>
            )}
          </div>
        </form>

        <div className="admin-toolbar-meta">
          <span className="small dim">
            {total === 0
              ? "0 packages matched"
              : `showing ${rangeStart.toLocaleString()}–${rangeEnd.toLocaleString()} of ${total.toLocaleString()} ${total === 1 ? "package" : "packages"}`}
          </span>

          {hasFilters && (
            <div className="admin-active-filters">
              {appliedQ.trim() && (
                <span className="bp-stamp bp-stamp-soft" style={{ textTransform: "none" }}>
                  q: {appliedQ.trim()}
                </span>
              )}
              {visibility !== "all" && (
                <span className="bp-stamp bp-stamp-soft" style={{ textTransform: "none" }}>
                  {visibility}
                </span>
              )}
              {origin !== "all" && (
                <span className="bp-stamp bp-stamp-soft" style={{ textTransform: "none" }}>
                  {origin}
                </span>
              )}
            </div>
          )}
        </div>

        {feedback && (
          <div className="admin-panel-notice">
            <div className={`note-line ${feedback.kind === "ok" ? "note-ok" : "note-high"} small`}>
              {feedback.text}
            </div>
          </div>
        )}

        {loading && items.length === 0 ? (
          <div className="admin-panel-empty dim small">loading packages...</div>
        ) : items.length === 0 ? (
          <div className="admin-panel-empty">
            <div className="empty-title">
              {hasFilters ? "no matching packages" : "no packages indexed yet"}
            </div>
            <p className="empty-copy">
              {appliedQ.trim()
                ? `nothing matched "${appliedQ.trim()}" with the current filters.`
                : hasFilters
                  ? "no packages match the selected visibility or origin filter."
                  : "the index does not have any packages yet."}
            </p>
            {hasFilters && (
              <div className="empty-actions">
                <button type="button" className="btn btn-sm" onClick={onReset}>
                  reset filters
                </button>
              </div>
            )}
          </div>
        ) : (
          <div className="admin-table-wrap" tabIndex={0} role="region" aria-label="Admin packages table">
            <table className="admin-pkg-table">
              <thead>
                <tr>
                  <th>package</th>
                  <th className="col-origin">origin</th>
                  <th className="col-vis">visibility</th>
                  <th className="col-ref">ref</th>
                  <th className="col-actions">actions</th>
                </tr>
              </thead>
              <tbody>
                {items.map((pkg) => (
                  <tr key={pkg.id} className={loading ? "is-loading" : undefined}>
                    <th className="cell-pkg">
                      <Link href={`/admin/packages/${encodeURIComponent(pkg.id)}`} className="admin-pkg-name">
                        {pkg.manifest_name}
                      </Link>
                      <div className="admin-pkg-coord mono">{pkg.canonical_coord}</div>
                    </th>
                    <td data-label="origin">
                      <span className={pkg.is_official ? "bp-stamp" : "bp-stamp bp-stamp-soft"}>
                        {pkg.is_official ? "official" : "community"}
                      </span>
                    </td>
                    <td data-label="visibility">
                      <span className={pkg.is_hidden ? "admin-status admin-status-hidden" : "admin-status admin-status-visible"}>
                        <span className="admin-status-dot" aria-hidden="true" />
                        {pkg.is_hidden ? "hidden" : "visible"}
                      </span>
                    </td>
                    <td data-label="ref" className="mono muted">
                      {pkg.latest_ref || "—"}
                    </td>
                    <td data-label="actions" className="cell-actions">
                      <div className="admin-row-actions">
                        <Link href={`/admin/packages/${encodeURIComponent(pkg.id)}`} className="btn btn-sm admin-act-btn">
                          inspect
                        </Link>
                        {!pkg.is_hidden ? (
                          <Link
                            href={packageHref(pkg)}
                            target="_blank"
                            rel="noreferrer"
                            className="btn btn-sm admin-act-btn"
                          >
                            public ↗
                          </Link>
                        ) : (
                          <span className="btn btn-sm admin-act-btn admin-act-disabled" aria-disabled="true">
                            public ↗
                          </span>
                        )}
                        {pkg.is_hidden ? (
                          <button
                            type="button"
                            className="btn btn-sm admin-act-btn admin-act-vis"
                            disabled={busyId === pkg.id}
                            onClick={() => void toggleVisibility(pkg, false)}
                          >
                            {busyId === pkg.id ? "..." : "unhide"}
                          </button>
                        ) : (
                          <button
                            type="button"
                            className="btn btn-danger btn-sm admin-act-btn admin-act-vis"
                            disabled={busyId === pkg.id}
                            onClick={() => setHideTarget(pkg)}
                          >
                            hide
                          </button>
                        )}
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}

        <footer className="admin-panel-foot">
          <span className="small dim">
            page {Math.floor(offset / PAGE_SIZE) + 1} of {Math.max(1, Math.ceil(total / PAGE_SIZE))}
          </span>
          <div className="admin-pager">
            <button
              type="button"
              className="btn btn-sm"
              disabled={!canPrev}
              onClick={() => void load(Math.max(0, offset - PAGE_SIZE))}
            >
              ← previous
            </button>
            <button
              type="button"
              className="btn btn-sm"
              disabled={!canNext}
              onClick={() => void load(offset + PAGE_SIZE)}
            >
              next →
            </button>
          </div>
        </footer>
      </section>

      <ConfirmDialog
        open={hideTarget !== null}
        title="hide package"
        description={
          hideTarget
            ? `Hide ${hideTarget.canonical_coord} from public search, detail pages, and API responses? You can unhide it anytime.`
            : ""
        }
        confirmLabel="confirm hide"
        busy={hideTarget !== null && busyId === hideTarget.id}
        onCancel={() => setHideTarget(null)}
        onConfirm={() => {
          if (hideTarget) void toggleVisibility(hideTarget, true);
        }}
      />
    </div>
  );
}
