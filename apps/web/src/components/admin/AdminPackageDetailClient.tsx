"use client";

import Link from "next/link";
import { useState } from "react";
import type { AdminPackageDetail } from "@/lib/admin";
import { packageHref } from "@/lib/api";
import { BloodManifest } from "../BloodManifest";
import { ConfirmDialog } from "./ConfirmDialog";

export function AdminPackageDetailClient({ initial }: { initial: AdminPackageDetail }) {
  const [pkg, setPkg] = useState(initial);
  const [busy, setBusy] = useState<"vis" | "reindex" | null>(null);
  const [confirmHide, setConfirmHide] = useState(false);
  const [feedback, setFeedback] = useState<{ kind: "ok" | "err"; text: string } | null>(null);

  const setVisibility = async (isHidden: boolean) => {
    setBusy("vis");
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
      setPkg((prev) => ({ ...prev, is_hidden: isHidden }));
      setConfirmHide(false);
      setFeedback({
        kind: "ok",
        text: isHidden ? "package hidden from public index." : "package is now visible publicly.",
      });
    } catch {
      setFeedback({ kind: "err", text: "could not reach admin api" });
    } finally {
      setBusy(null);
    }
  };

  const triggerReindex = async () => {
    setBusy("reindex");
    setFeedback(null);
    try {
      const res = await fetch(`/api/admin/packages/${encodeURIComponent(pkg.id)}/reindex`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: "{}",
      });
      const data = await res.json().catch(() => null);
      if (!res.ok) {
        setFeedback({ kind: "err", text: data?.error?.message || "failed to enqueue re-index" });
        return;
      }
      setFeedback({ kind: "ok", text: "re-index job queued for the background worker." });
    } catch {
      setFeedback({ kind: "err", text: "could not reach admin api" });
    } finally {
      setBusy(null);
    }
  };

  return (
    <div className="stack-lg">
      <div style={{ display: "flex", flexWrap: "wrap", justifyContent: "space-between", alignItems: "flex-start", gap: "1rem" }}>
        <div className="stack" style={{ gap: "0.4rem" }}>
          <Link href="/admin/packages" className="small muted">← back to packages</Link>
          <h1 className="detail-title" style={{ fontSize: "2rem" }}>{pkg.manifest_name}</h1>
          <div className="detail-coord">{pkg.canonical_coord}</div>
          <div className="detail-badges">
            <span className={pkg.is_official ? "bp-stamp" : "bp-stamp bp-stamp-soft"}>
              {pkg.is_official ? "official" : "community"}
            </span>
            <span className={pkg.is_hidden ? "bp-stamp bp-stamp-warn" : "bp-stamp bp-stamp-pure"}>
              {pkg.is_hidden ? "hidden" : "visible"}
            </span>
            {pkg.latest_has_ffi && <span className="bp-stamp bp-stamp-warn">ffi</span>}
          </div>
        </div>

        <div style={{ display: "flex", flexWrap: "wrap", gap: "0.5rem" }}>
          {!pkg.is_hidden && (
            <Link href={packageHref(pkg)} target="_blank" rel="noreferrer" className="btn btn-sm">
              public page ↗
            </Link>
          )}
          <button type="button" className="btn btn-primary btn-sm" onClick={triggerReindex} disabled={busy !== null}>
            {busy === "reindex" ? "queueing..." : "sync now"}
          </button>
          {pkg.is_hidden ? (
            <button type="button" className="btn btn-sm" onClick={() => setVisibility(false)} disabled={busy !== null}>
              {busy === "vis" ? "updating..." : "unhide"}
            </button>
          ) : (
            <button type="button" className="btn btn-danger btn-sm" onClick={() => setConfirmHide(true)} disabled={busy !== null}>
              hide
            </button>
          )}
        </div>
      </div>

      {feedback && (
        <div className={`note-line ${feedback.kind === "ok" ? "note-ok" : "note-high"} small`}>
          {feedback.text}
        </div>
      )}

      <div className="detail-grid">
        <div className="stack-lg">
          <section className="stack" style={{ gap: "0.6rem" }}>
            <h2 className="bp-heading" style={{ fontSize: "1rem" }}>manifest preview (package.blood)</h2>
            {pkg.latest_version?.parse_error && (
              <div className="note-line note-high small">
                <strong>parse error:</strong> {pkg.latest_version.parse_error}
              </div>
            )}
            {pkg.latest_version?.raw_manifest ? (
              <BloodManifest source={pkg.latest_version.raw_manifest} />
            ) : (
              <div className="empty-state">
                <div className="empty-title">no manifest stored</div>
                <p className="empty-copy">trigger a re-index to fetch package.blood from GitHub.</p>
              </div>
            )}
          </section>

          <section className="stack" style={{ gap: "0.6rem" }}>
            <h2 className="bp-heading" style={{ fontSize: "1rem" }}>admin audit history</h2>
            {pkg.audit_history.length === 0 ? (
              <div className="dim small">no admin actions recorded for this package yet.</div>
            ) : (
              <div className="meta-kv">
                {pkg.audit_history.map((log) => (
                  <div key={log.id} className="meta-row" style={{ gridTemplateColumns: "160px 1fr" }}>
                    <span className="meta-k mono">{new Date(log.created_at).toISOString().slice(0, 19).replace("T", " ")}</span>
                    <span className="meta-v mono">{log.action} · {log.admin_email}</span>
                  </div>
                ))}
              </div>
            )}
          </section>
        </div>

        <aside className="detail-side">
          <section className="side-block">
            <h2 className="side-label">raw metadata</h2>
            <div className="meta-kv">
              <div className="meta-row"><span className="meta-k">id</span><span className="meta-v mono">{pkg.id}</span></div>
              <div className="meta-row"><span className="meta-k">source</span><span className="meta-v">{pkg.discovery_source}</span></div>
              <div className="meta-row"><span className="meta-k">license</span><span className="meta-v">{pkg.license_spdx || "—"}</span></div>
              <div className="meta-row"><span className="meta-k">stars / forks</span><span className="meta-v">{pkg.stars.toLocaleString()} / {pkg.forks.toLocaleString()}</span></div>
              <div className="meta-row"><span className="meta-k">latest ref</span><span className="meta-v mono">{pkg.latest_version?.git_ref || "—"}</span></div>
              <div className="meta-row"><span className="meta-k">commit sha</span><span className="meta-v mono">{pkg.latest_version?.resolved_commit_sha || "—"}</span></div>
              <div className="meta-row"><span className="meta-k">manifest sha</span><span className="meta-v mono">{pkg.latest_version?.manifest_sha256?.slice(0, 16) || "—"}</span></div>
              <div className="meta-row"><span className="meta-k">caps mode</span><span className="meta-v mono">{pkg.latest_caps_mode}</span></div>
              <div className="meta-row"><span className="meta-k">parse status</span><span className="meta-v mono">{pkg.latest_version?.parse_status || "—"}</span></div>
              <div className="meta-row"><span className="meta-k">last synced</span><span className="meta-v mono">{pkg.last_synced_at ? pkg.last_synced_at.slice(0, 19).replace("T", " ") : "—"}</span></div>
            </div>
          </section>

          {pkg.sync_state && (
            <section className="side-block">
              <h2 className="side-label">sync state</h2>
              <div className="meta-kv">
                <div className="meta-row"><span className="meta-k">status</span><span className="meta-v mono">{pkg.sync_state.last_sync_status || "—"}</span></div>
                <div className="meta-row"><span className="meta-k">last checked</span><span className="meta-v mono">{pkg.sync_state.last_checked_at ? pkg.sync_state.last_checked_at.slice(0, 19).replace("T", " ") : "—"}</span></div>
                <div className="meta-row"><span className="meta-k">last changed</span><span className="meta-v mono">{pkg.sync_state.last_changed_at ? pkg.sync_state.last_changed_at.slice(0, 19).replace("T", " ") : "—"}</span></div>
                <div className="meta-row"><span className="meta-k">last sha</span><span className="meta-v mono">{pkg.sync_state.last_commit_sha ? pkg.sync_state.last_commit_sha.slice(0, 12) : "—"}</span></div>
                <div className="meta-row"><span className="meta-k">http status</span><span className="meta-v mono">{pkg.sync_state.last_http_status}</span></div>
                <div className="meta-row"><span className="meta-k">failures</span><span className="meta-v mono">{pkg.sync_state.consecutive_failures}</span></div>
                {pkg.sync_state.last_error && (
                  <div className="meta-row"><span className="meta-k">last error</span><span className="meta-v" style={{ color: "var(--bp-warn)" }}>{pkg.sync_state.last_error}</span></div>
                )}
              </div>
            </section>
          )}
        </aside>
      </div>

      <ConfirmDialog
        open={confirmHide}
        title="hide package"
        description={`Hide ${pkg.canonical_coord} from the public index and API responses? You can unhide it anytime.`}
        confirmLabel="confirm hide"
        busy={busy === "vis"}
        onCancel={() => setConfirmHide(false)}
        onConfirm={() => void setVisibility(true)}
      />
    </div>
  );
}
