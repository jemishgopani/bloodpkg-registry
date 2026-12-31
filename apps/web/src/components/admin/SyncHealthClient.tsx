"use client";

import Link from "next/link";
import { useState } from "react";
import type { AdminSyncHealth } from "@/lib/admin";

type Tab = "sync" | "parse" | "mutations";

export function SyncHealthClient({ initial }: { initial: AdminSyncHealth }) {
  const [tab, setTab] = useState<Tab>("sync");
  const [health, setHealth] = useState(initial);
  const [busyId, setBusyId] = useState<string | null>(null);
  const [refreshing, setRefreshing] = useState(false);
  const [feedback, setFeedback] = useState<{ kind: "ok" | "err"; text: string } | null>(null);

  const refresh = async () => {
    setRefreshing(true);
    setFeedback(null);
    try {
      const res = await fetch("/api/admin/health", { cache: "no-store" });
      const data = await res.json().catch(() => null);
      if (!res.ok) {
        setFeedback({ kind: "err", text: data?.error?.message || "failed to load sync health" });
        return;
      }
      setHealth(data as AdminSyncHealth);
    } catch {
      setFeedback({ kind: "err", text: "could not reach admin api" });
    } finally {
      setRefreshing(false);
    }
  };

  const reindex = async (packageId: string, coord: string) => {
    setBusyId(packageId);
    setFeedback(null);
    try {
      const res = await fetch(`/api/admin/packages/${encodeURIComponent(packageId)}/reindex`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: "{}",
      });
      const data = await res.json().catch(() => null);
      if (!res.ok) {
        setFeedback({ kind: "err", text: data?.error?.message || `re-index failed for ${coord}` });
        return;
      }
      setFeedback({ kind: "ok", text: `re-index job queued for ${coord}.` });
    } catch {
      setFeedback({ kind: "err", text: `could not enqueue re-index for ${coord}` });
    } finally {
      setBusyId(null);
    }
  };

  return (
    <div className="stack-lg">
      <section className="stats-strip" aria-label="Sync status counts">
        <div className="stat-item">
          <div className="stat-value">{health.summary?.ok ?? 0}</div>
          <div className="stat-label">updated (ok)</div>
        </div>
        <div className="stat-item">
          <div className="stat-value">{health.summary?.unchanged ?? 0}</div>
          <div className="stat-label">unchanged</div>
        </div>
        <div className="stat-item">
          <div className="stat-value" style={{ color: (health.summary?.error ?? 0) > 0 ? "var(--bp-warn)" : undefined }}>
            {health.summary?.error ?? 0}
          </div>
          <div className="stat-label">errors</div>
        </div>
        <div className="stat-item">
          <div className="stat-value" style={{ color: (health.summary?.missing ?? 0) > 0 ? "var(--bp-red)" : undefined }}>
            {health.summary?.missing ?? 0}
          </div>
          <div className="stat-label">missing</div>
        </div>
        <div className="stat-item">
          <div className="stat-value">{health.summary?.pending ?? 0}</div>
          <div className="stat-label">pending</div>
        </div>
      </section>

      <div style={{ display: "flex", flexWrap: "wrap", justifyContent: "space-between", alignItems: "center", gap: "0.75rem" }}>
        <div className="tablist" role="tablist" aria-label="Sync health category" style={{ marginBlockEnd: 0, flex: "1 1 auto" }}>
          <button type="button" role="tab" aria-selected={tab === "sync"} className="tab-btn" onClick={() => setTab("sync")}>
            sync failures ({health.sync_failures.length})
          </button>
          <button type="button" role="tab" aria-selected={tab === "parse"} className="tab-btn" onClick={() => setTab("parse")}>
            parse failures ({health.parse_failures.length})
          </button>
          <button type="button" role="tab" aria-selected={tab === "mutations"} className="tab-btn" onClick={() => setTab("mutations")}>
            tag mutations ({health.recent_mutations.length})
          </button>
        </div>
        <button type="button" className="btn btn-sm" onClick={() => void refresh()} disabled={refreshing}>
          {refreshing ? "refreshing..." : "refresh"}
        </button>
      </div>

      {feedback && (
        <div className={`note-line ${feedback.kind === "ok" ? "note-ok" : "note-high"} small`}>
          {feedback.text}
        </div>
      )}

      {tab === "sync" && (
        health.sync_failures.length === 0 ? (
          <div className="empty-state">
            <div className="empty-title">no sync failures</div>
            <p className="empty-copy">all indexed repositories are syncing without recorded errors.</p>
          </div>
        ) : (
          <div className="table-wrapper" tabIndex={0} role="region" aria-label="Sync failures">
            <table className="data-table">
              <thead>
                <tr>
                  <th>package</th>
                  <th>failures</th>
                  <th>http</th>
                  <th>last error</th>
                  <th>actions</th>
                </tr>
              </thead>
              <tbody>
                {health.sync_failures.map((it) => (
                  <tr key={it.package_id}>
                    <th>
                      <Link href={`/admin/packages/${encodeURIComponent(it.package_id)}`} className="bp-text-link">
                        {it.manifest_name}
                      </Link>
                      <div className="small dim mono" style={{ fontWeight: 400 }}>{it.canonical_coord}</div>
                    </th>
                    <td data-label="failures">
                      <span className={it.last_sync_status === "missing" ? "bp-stamp bp-stamp-high" : "bp-stamp bp-stamp-warn"}>
                        {it.last_sync_status || "error"} · {it.consecutive_failures}×
                      </span>
                    </td>
                    <td data-label="http" className="mono muted">{it.last_http_status || "—"}</td>
                    <td data-label="last error" className="small" style={{ color: "var(--bp-warn)" }}>
                      {it.last_error || "—"}
                    </td>
                    <td data-label="actions">
                      <button
                        type="button"
                        className="btn btn-primary btn-sm"
                        disabled={busyId === it.package_id}
                        onClick={() => void reindex(it.package_id, it.canonical_coord)}
                      >
                        {busyId === it.package_id ? "queueing..." : "re-index"}
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )
      )}

      {tab === "parse" && (
        health.parse_failures.length === 0 ? (
          <div className="empty-state">
            <div className="empty-title">no parse failures</div>
            <p className="empty-copy">every latest package.blood manifest parsed cleanly.</p>
          </div>
        ) : (
          <div className="table-wrapper" tabIndex={0} role="region" aria-label="Parse failures">
            <table className="data-table">
              <thead>
                <tr>
                  <th>package</th>
                  <th>ref</th>
                  <th>parse error</th>
                  <th>actions</th>
                </tr>
              </thead>
              <tbody>
                {health.parse_failures.map((it) => (
                  <tr key={it.package_id}>
                    <th>
                      <Link href={`/admin/packages/${encodeURIComponent(it.package_id)}`} className="bp-text-link">
                        {it.manifest_name}
                      </Link>
                      <div className="small dim mono" style={{ fontWeight: 400 }}>{it.canonical_coord}</div>
                    </th>
                    <td data-label="ref" className="mono muted">{it.latest_ref || "—"}</td>
                    <td data-label="parse error" className="small" style={{ color: "var(--bp-warn)" }}>
                      {it.parse_error || "parse failed"}
                    </td>
                    <td data-label="actions">
                      <button
                        type="button"
                        className="btn btn-primary btn-sm"
                        disabled={busyId === it.package_id}
                        onClick={() => void reindex(it.package_id, it.canonical_coord)}
                      >
                        {busyId === it.package_id ? "queueing..." : "re-index"}
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )
      )}

      {tab === "mutations" && (
        health.recent_mutations.length === 0 ? (
          <div className="empty-state">
            <div className="empty-title">no tag mutations detected</div>
            <p className="empty-copy">whenever a previously indexed git tag resolves to a new commit sha, it appears here.</p>
          </div>
        ) : (
          <div className="table-wrapper" tabIndex={0} role="region" aria-label="Recent tag mutations">
            <table className="data-table">
              <thead>
                <tr>
                  <th>package</th>
                  <th>ref</th>
                  <th>sha change</th>
                  <th>detected (utc)</th>
                </tr>
              </thead>
              <tbody>
                {health.recent_mutations.map((m) => (
                  <tr key={m.id}>
                    <th>
                      <Link href={`/admin/packages/${encodeURIComponent(m.package_id)}`} className="bp-text-link">
                        {m.manifest_name}
                      </Link>
                      <div className="small dim mono" style={{ fontWeight: 400 }}>{m.canonical_coord}</div>
                    </th>
                    <td data-label="ref" className="mono">{m.git_ref}</td>
                    <td data-label="sha change" className="mono small" style={{ color: "var(--bp-red-hi)" }}>
                      {m.previous_sha.slice(0, 10)} → {m.new_sha.slice(0, 10)}
                    </td>
                    <td data-label="detected" className="mono muted">
                      {new Date(m.detected_at).toISOString().replace("T", " ").slice(0, 19)}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )
      )}
    </div>
  );
}
