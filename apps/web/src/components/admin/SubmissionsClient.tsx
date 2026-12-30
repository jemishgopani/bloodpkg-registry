"use client";

import { useState } from "react";
import type { AdminSubmission } from "@/lib/admin";
import { safeExternalHref } from "@/lib/api";
import { ConfirmDialog } from "./ConfirmDialog";

const TABS = ["pending", "indexed", "rejected", "failed", "all"] as const;

export function SubmissionsClient({ initialItems }: { initialItems: AdminSubmission[] }) {
  const [statusFilter, setStatusFilter] = useState<string>("pending");
  const [items, setItems] = useState<AdminSubmission[]>(initialItems);
  const [notes, setNotes] = useState<Record<string, string>>({});
  const [busyId, setBusyId] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);
  const [feedback, setFeedback] = useState<{ kind: "ok" | "err"; text: string } | null>(null);
  const [rejectTarget, setRejectTarget] = useState<AdminSubmission | null>(null);

  const loadStatus = async (status: string) => {
    setStatusFilter(status);
    setLoading(true);
    setFeedback(null);
    try {
      const res = await fetch(`/api/admin/submissions?status=${encodeURIComponent(status)}`, {
        cache: "no-store",
      });
      const data = await res.json().catch(() => null);
      if (!res.ok) {
        setFeedback({ kind: "err", text: data?.error?.message || "failed to load submissions" });
        return;
      }
      setItems(data?.items ?? []);
    } catch {
      setFeedback({ kind: "err", text: "could not reach admin api" });
    } finally {
      setLoading(false);
    }
  };

  const act = async (sub: AdminSubmission, action: "approve" | "reject") => {
    setBusyId(sub.id);
    setFeedback(null);
    try {
      const res = await fetch(`/api/admin/submissions/${encodeURIComponent(sub.id)}/${action}`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ internal_note: notes[sub.id] ?? sub.internal_note ?? "" }),
      });
      const data = await res.json().catch(() => null);
      if (!res.ok) {
        setFeedback({ kind: "err", text: data?.error?.message || `${action} failed` });
        return;
      }
      setFeedback({
        kind: "ok",
        text:
          action === "approve"
            ? `approved ${sub.canonical_coord} — queued for crawling.`
            : data?.email_sent
              ? `rejected ${sub.canonical_coord} — decision email sent.`
              : `rejected ${sub.canonical_coord}.`,
      });
      setRejectTarget(null);
      await loadStatus(statusFilter);
    } catch {
      setFeedback({ kind: "err", text: `failed to ${action} submission` });
    } finally {
      setBusyId(null);
    }
  };

  return (
    <div className="stack-lg">
      <div className="tablist" role="tablist" aria-label="Submission status">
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
        <div className="dim small">loading submissions...</div>
      ) : items.length === 0 ? (
        <div className="empty-state">
          <div className="empty-title">no {statusFilter} submissions</div>
          <p className="empty-copy">
            {statusFilter === "pending"
              ? "the submission queue is clear. new repositories submitted at /submit will appear here."
              : `no submissions currently match status "${statusFilter}".`}
          </p>
          <div className="empty-actions">
            <button type="button" className="btn btn-sm" onClick={() => void loadStatus(statusFilter)}>
              refresh
            </button>
          </div>
        </div>
      ) : (
        <div className="pkg-list">
          {items.map((sub) => {
            const href = safeExternalHref(sub.repo_url);
            const canReview = sub.status === "queued" || sub.status === "processing" || sub.status === "failed";
            return (
              <div key={sub.id} className="admin-sub-row">
                <div className="stack" style={{ gap: "0.4rem" }}>
                  <div style={{ display: "flex", flexWrap: "wrap", alignItems: "center", gap: "0.55rem" }}>
                    <span className="pkg-row-name" style={{ fontSize: "1.02rem" }}>{sub.canonical_coord}</span>
                    <span
                      className={
                        sub.status === "indexed"
                          ? "bp-stamp bp-stamp-pure"
                          : sub.status === "rejected" || sub.status === "failed"
                            ? "bp-stamp bp-stamp-warn"
                            : "bp-stamp bp-stamp-info"
                      }
                    >
                      {sub.status}
                    </span>
                  </div>

                  <div className="meta-kv" style={{ maxInlineSize: "680px" }}>
                    <div className="meta-row">
                      <span className="meta-k">repository</span>
                      <span className="meta-v mono">
                        {href ? (
                          <a href={href} target="_blank" rel="noreferrer" className="bp-text-link">
                            {sub.repo_url} ↗
                          </a>
                        ) : (
                          sub.repo_url
                        )}
                      </span>
                    </div>
                    <div className="meta-row">
                      <span className="meta-k">subpath</span>
                      <span className="meta-v mono">{sub.subpath || "(root)"}</span>
                    </div>
                    <div className="meta-row">
                      <span className="meta-k">submitter</span>
                      <span className="meta-v mono">{sub.submitter_email || "—"}</span>
                    </div>
                    <div className="meta-row">
                      <span className="meta-k">submitted</span>
                      <span className="meta-v mono">{new Date(sub.created_at).toISOString().replace("T", " ").slice(0, 19)} UTC</span>
                    </div>
                    {sub.note && (
                      <div className="meta-row">
                        <span className="meta-k">user note</span>
                        <span className="meta-v">{sub.note}</span>
                      </div>
                    )}
                    {sub.error_message && (
                      <div className="meta-row">
                        <span className="meta-k">error</span>
                        <span className="meta-v" style={{ color: "var(--bp-warn)" }}>{sub.error_message}</span>
                      </div>
                    )}
                    {sub.reviewed_by && (
                      <div className="meta-row">
                        <span className="meta-k">reviewed by</span>
                        <span className="meta-v mono">{sub.reviewed_by}</span>
                      </div>
                    )}
                  </div>
                </div>

                {canReview && (
                  <div className="admin-sub-actions">
                    <div className="field">
                      <label htmlFor={`note-${sub.id}`}>internal note (optional)</label>
                      <textarea
                        id={`note-${sub.id}`}
                        className="textarea"
                        rows={2}
                        maxLength={1000}
                        placeholder="reason or audit note..."
                        value={notes[sub.id] ?? sub.internal_note ?? ""}
                        onChange={(e) => setNotes((prev) => ({ ...prev, [sub.id]: e.target.value }))}
                      />
                    </div>
                    <div style={{ display: "flex", gap: "0.5rem" }}>
                      <button
                        type="button"
                        className="btn btn-primary btn-sm"
                        disabled={busyId === sub.id}
                        onClick={() => act(sub, "approve")}
                      >
                        {busyId === sub.id ? "approving..." : "approve"}
                      </button>
                      <button
                        type="button"
                        className="btn btn-danger btn-sm"
                        disabled={busyId === sub.id}
                        onClick={() => setRejectTarget(sub)}
                      >
                        reject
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
        open={rejectTarget !== null}
        title="reject submission"
        description={
          rejectTarget
            ? `Reject ${rejectTarget.canonical_coord}? It will not be crawled or added to the public index.`
            : ""
        }
        confirmLabel="confirm reject"
        busy={rejectTarget !== null && busyId === rejectTarget.id}
        onCancel={() => setRejectTarget(null)}
        onConfirm={() => {
          if (rejectTarget) void act(rejectTarget, "reject");
        }}
      />
    </div>
  );
}
