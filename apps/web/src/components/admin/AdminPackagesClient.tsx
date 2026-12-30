"use client";

import Link from "next/link";
import { useState } from "react";
import type { AdminPackageSummary } from "@/lib/admin";
import { packageHref } from "@/lib/api";
import { ConfirmDialog } from "./ConfirmDialog";

export function AdminPackagesClient({
  initialItems,
  initialTotal,
}: {
  initialItems: AdminPackageSummary[];
  initialTotal: number;
}) {
  const [items, setItems] = useState(initialItems);
  const [total, setTotal] = useState(initialTotal);
  const [q, setQ] = useState("");
  const [visibility, setVisibility] = useState("all");
  const [origin, setOrigin] = useState("all");
  const [loading, setLoading] = useState(false);
  const [busyId, setBusyId] = useState<string | null>(null);
  const [hideTarget, setHideTarget] = useState<AdminPackageSummary | null>(null);
  const [feedback, setFeedback] = useState<{ kind: "ok" | "err"; text: string } | null>(null);

  const search = async (e?: React.FormEvent, overrides?: { q?: string; visibility?: string; origin?: string }) => {
    e?.preventDefault();
    setLoading(true);
    setFeedback(null);
    const sp = new URLSearchParams({
      q: overrides?.q ?? q,
      visibility: overrides?.visibility ?? visibility,
      origin: overrides?.origin ?? origin,
      limit: "50",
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
    } catch {
      setFeedback({ kind: "err", text: "could not reach admin api" });
    } finally {
      setLoading(false);
    }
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
      setFeedback({
        kind: "ok",
        text: isHidden ? `hidden ${pkg.canonical_coord} from public index.` : `restored ${pkg.canonical_coord}.`,
      });
      setHideTarget(null);
    } catch {
      setFeedback({ kind: "err", text: "failed to update package visibility" });
    } finally {
      setBusyId(null);
    }
  };

  return (
    <div className="stack-lg">
      <form onSubmit={search} className="admin-filter-row" role="search">
        <input
          type="search"
          className="input"
          placeholder="search name, owner, repo, coord..."
          value={q}
          onChange={(e) => setQ(e.target.value)}
          style={{ flex: "1 1 220px" }}
        />
        <select
          className="select"
          style={{ inlineSize: "auto" }}
          aria-label="Visibility"
          value={visibility}
          onChange={(e) => {
            setVisibility(e.target.value);
            void search(undefined, { visibility: e.target.value });
          }}
        >
          <option value="all">all visibility</option>
          <option value="visible">visible</option>
          <option value="hidden">hidden</option>
        </select>
        <select
          className="select"
          style={{ inlineSize: "auto" }}
          aria-label="Origin"
          value={origin}
          onChange={(e) => {
            setOrigin(e.target.value);
            void search(undefined, { origin: e.target.value });
          }}
        >
          <option value="all">all origin</option>
          <option value="official">official</option>
          <option value="community">community</option>
        </select>
        <button type="submit" className="btn btn-primary btn-sm">
          search
        </button>
      </form>

      <div className="small dim">{total.toLocaleString()} {total === 1 ? "package" : "packages"} total</div>

      {feedback && (
        <div className={`note-line ${feedback.kind === "ok" ? "note-ok" : "note-high"} small`}>
          {feedback.text}
        </div>
      )}

      {loading ? (
        <div className="dim small">loading packages...</div>
      ) : items.length === 0 ? (
        <div className="empty-state">
          <div className="empty-title">
            {q.trim() || visibility !== "all" || origin !== "all"
              ? "no matching packages"
              : "no packages indexed yet"}
          </div>
          <p className="empty-copy">
            {q.trim()
              ? `nothing matched "${q.trim()}" with the current filters.`
              : visibility !== "all" || origin !== "all"
                ? "no packages match the selected visibility or origin filter."
                : "the index does not have any packages yet."}
          </p>
          {(q.trim() || visibility !== "all" || origin !== "all") && (
            <div className="empty-actions">
              <button
                type="button"
                className="btn btn-sm"
                onClick={() => {
                  setQ("");
                  setVisibility("all");
                  setOrigin("all");
                  void search(undefined, { q: "", visibility: "all", origin: "all" });
                }}
              >
                reset filters
              </button>
            </div>
          )}
        </div>
      ) : (
        <div className="table-wrapper" tabIndex={0} role="region" aria-label="Admin packages list">
          <table className="data-table">
            <thead>
              <tr>
                <th>package</th>
                <th>origin</th>
                <th>visibility</th>
                <th>ref</th>
                <th>actions</th>
              </tr>
            </thead>
            <tbody>
              {items.map((pkg) => (
                <tr key={pkg.id}>
                  <th>
                    <Link href={`/admin/packages/${encodeURIComponent(pkg.id)}`} className="bp-text-link">
                      {pkg.manifest_name}
                    </Link>
                    <div className="small dim mono" style={{ fontWeight: 400 }}>{pkg.canonical_coord}</div>
                  </th>
                  <td data-label="origin">
                    <span className={pkg.is_official ? "bp-stamp" : "bp-stamp bp-stamp-soft"}>
                      {pkg.is_official ? "official" : "community"}
                    </span>
                  </td>
                  <td data-label="visibility">
                    <span className={pkg.is_hidden ? "bp-stamp bp-stamp-warn" : "bp-stamp bp-stamp-pure"}>
                      {pkg.is_hidden ? "hidden" : "visible"}
                    </span>
                  </td>
                  <td data-label="ref" className="mono muted">{pkg.latest_ref || "—"}</td>
                  <td data-label="actions">
                    <div style={{ display: "flex", flexWrap: "wrap", gap: "0.45rem" }}>
                      <Link href={`/admin/packages/${encodeURIComponent(pkg.id)}`} className="btn btn-sm">
                        inspect
                      </Link>
                      {!pkg.is_hidden && (
                        <Link href={packageHref(pkg)} target="_blank" rel="noreferrer" className="btn btn-sm">
                          public ↗
                        </Link>
                      )}
                      {pkg.is_hidden ? (
                        <button
                          type="button"
                          className="btn btn-sm"
                          disabled={busyId === pkg.id}
                          onClick={() => toggleVisibility(pkg, false)}
                        >
                          {busyId === pkg.id ? "..." : "unhide"}
                        </button>
                      ) : (
                        <button
                          type="button"
                          className="btn btn-danger btn-sm"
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
