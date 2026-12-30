"use client";

import Link from "next/link";
import { useState } from "react";
import type { AdminReport } from "@/lib/admin";
import { packageHref } from "@/lib/api";
import { ConfirmDialog } from "./ConfirmDialog";

const TABS = ["open", "reviewing", "resolved", "dismissed", "all"] as const;
const HIGH_REASONS = new Set(["malware", "tag_tampering", "typosquatting"]);

export function ReportsClient({ initialItems }: { initialItems: AdminReport[] }) {
  const [statusFilter, setStatusFilter] = useState<string>("open");
  const [items, setItems] = useState<AdminReport[]>(initialItems);
  const [notes, setNotes] = useState<Record<string, string>>({});
  const [busyId, setBusyId] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);
  const [feedback, setFeedback] = useState<{ kind: "ok" | "err"; text: string } | null>(null);
  const [pendingAction, setPendingAction] = useState<{ report: AdminReport; action: "resolve" | "dismiss" } | null>(null);

  const loadStatus = async (status: string) => {
    setStatusFilter(status);
    setLoading(true);
    setFeedback(null);
    try {
      const res = await fetch(`/api/admin/reports?status=${encodeURIComponent(status)}`, {
        cache: "no-store",
      });
      const data = await res.json().catch(() => null);
      if (!res.ok) {
        setFeedback({ kind: "err", text: data?.error?.message || "failed to load reports" });
        return;
      }
      setItems(data?.items ?? []);
    } catch {
      setFeedback({ kind: "err", text: "could not reach admin api" });
    } finally {
      setLoading(false);
    }
  };

  const act = async (report: AdminReport, action: "resolve" | "dismiss") => {
    setBusyId(report.id);
    setFeedback(null);
    try {
      const res = await fetch(`/api/admin/reports/${encodeURIComponent(report.id)}/${action}`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ moderator_note: notes[report.id] ?? report.moderator_note ?? "" }),
      });
      const data = await res.json().catch(() => null);
      if (!res.ok) {
        setFeedback({ kind: "err", text: data?.error?.message || `${action} failed` });
        return;
      }
      setFeedback({
        kind: "ok",
        text:
          action === "resolve"
            ? `resolved report for ${report.canonical_coord}.`
            : `dismissed report for ${report.canonical_coord}.`,
      });
      setPendingAction(null);
      await loadStatus(statusFilter);
    } catch {
      setFeedback({ kind: "err", text: `failed to ${action} report` });
    } finally {
      setBusyId(null);
    }
  };

  return (
    <div className="stack-lg">
      <div className="tablist" role="tablist" aria-label="Report status">
        {TABS.map((t) => (
          <button
            key={t}
            type="button"
            role="tab"
            aria-selected={statusFilter === t}
            className="tab-btn"
            onClick={() => loadStatus(t)}
          >
            {t}
          </button>
        ))}
      </div>

      {feedback && (
        <div className={`note-line ${feedback.kind === "ok" ? "note-ok" : "note-high"} small`}>
          {feedback.text}
        </div>
      )}

      {loading ? (
        <div className="dim small">loading reports...</div>
      ) : items.length === 0 ? (
        <div className="empty-state">
          <div className="empty-title">no {statusFilter} reports</div>
          <p className="empty-copy">
            {statusFilter === "open"
              ? "no open package reports waiting for triage."
              : `no reports currently match status "${statusFilter}".`}
          </p>
        </div>
      ) : (
        <div className="pkg-list">
          {items.map((rep) => {
            const publicHref = packageHref(rep);
            const isOpen = rep.status === "open" || rep.status === "reviewing";
            return (
              <div key={rep.id} className="admin-sub-row">
                <div className="stack" style={{ gap: "0.4rem" }}>
                  <div style={{ display: "flex", flexWrap: "wrap", alignItems: "center", gap: "0.55rem" }}>
                    <span className="pkg-row-name" style={{ fontSize: "1.02rem" }}>{rep.canonical_coord}</span>
                    <span className={HIGH_REASONS.has(rep.reason) ? "bp-stamp bp-stamp-high" : "bp-stamp bp-stamp-warn"}>
                      {rep.reason.replaceAll("_", " ")}
                    </span>
                    <span
                      className={
                        rep.status === "resolved"
                          ? "bp-stamp bp-stamp-pure"
                          : rep.status === "dismissed"
                            ? "bp-stamp bp-stamp-soft"
                            : "bp-stamp bp-stamp-info"
                      }
                    >
                      {rep.status}
                    </span>
                    {rep.is_hidden && <span className="bp-stamp bp-stamp-warn">hidden</span>}
                  </div>

                  <div className="meta-kv" style={{ maxInlineSize: "680px" }}>
                    <div className="meta-row">
                      <span className="meta-k">package</span>
                      <span className="meta-v" style={{ display: "flex", flexWrap: "wrap", gap: "0.75rem" }}>
                        <Link href={`/admin/packages/${encodeURIComponent(rep.package_id)}`} className="bp-text-link">
                          manage / hide ↗
                        </Link>
                        <Link href={publicHref} target="_blank" rel="noreferrer" className="muted">
                          public page ↗
                        </Link>
                      </span>
                    </div>
                    <div className="meta-row">
                      <span className="meta-k">ref</span>
                      <span className="meta-v mono">{rep.version_ref || "—"}</span>
                    </div>
                    <div className="meta-row">
                      <span className="meta-k">commit sha</span>
                      <span className="meta-v mono">{rep.commit_sha || "—"}</span>
                    </div>
                    <div className="meta-row">
                      <span className="meta-k">reported</span>
                      <span className="meta-v mono">{new Date(rep.created_at).toISOString().replace("T", " ").slice(0, 19)} UTC</span>
                    </div>
                    <div className="meta-row">
                      <span className="meta-k">details</span>
                      <span className="meta-v" style={{ whiteSpace: "pre-wrap" }}>{rep.details || "—"}</span>
                    </div>
                    {!isOpen && rep.moderator_note && (
                      <div className="meta-row">
                        <span className="meta-k">mod note</span>
                        <span className="meta-v">{rep.moderator_note}</span>
                      </div>
                    )}
                    {rep.resolved_at && (
                      <div className="meta-row">
                        <span className="meta-k">closed</span>
                        <span className="meta-v mono">{new Date(rep.resolved_at).toISOString().replace("T", " ").slice(0, 19)} UTC</span>
                      </div>
                    )}
                  </div>
                </div>

                {isOpen && (
                  <div className="admin-sub-actions">
                    <div className="field">
                      <label htmlFor={`mod-note-${rep.id}`}>moderator note (optional)</label>
                      <textarea
                        id={`mod-note-${rep.id}`}
                        className="textarea"
                        rows={2}
                        maxLength={1000}
                        placeholder="action taken or triage note..."
                        value={notes[rep.id] ?? rep.moderator_note ?? ""}
                        onChange={(e) => setNotes((prev) => ({ ...prev, [rep.id]: e.target.value }))}
                      />
                    </div>
                    <div style={{ display: "flex", gap: "0.5rem" }}>
                      <button
                        type="button"
                        className="btn btn-primary btn-sm"
                        disabled={busyId === rep.id}
                        onClick={() => setPendingAction({ report: rep, action: "resolve" })}
                      >
                        resolve
                      </button>
                      <button
                        type="button"
                        className="btn btn-danger btn-sm"
                        disabled={busyId === rep.id}
                        onClick={() => setPendingAction({ report: rep, action: "dismiss" })}
                      >
                        dismiss
                      </button>
                    </div>
                  </div>
                )}
              </div>
            );
          })}
        </div>
      )}

      <ConfirmDialog
        open={pendingAction !== null}
        title={pendingAction?.action === "resolve" ? "resolve report" : "dismiss report"}
        description={
          pendingAction
            ? `${pendingAction.action === "resolve" ? "Mark resolved" : "Dismiss"} the "${pendingAction.report.reason.replaceAll("_", " ")}" report for ${pendingAction.report.canonical_coord}?`
            : ""
        }
        confirmLabel={pendingAction?.action === "resolve" ? "confirm resolve" : "confirm dismiss"}
        busy={pendingAction !== null && busyId === pendingAction.report.id}
        onCancel={() => setPendingAction(null)}
        onConfirm={() => {
          if (pendingAction) void act(pendingAction.report, pendingAction.action);
        }}
      />
    </div>
  );
}
