"use client";

import { useEffect, useId, useRef, useState } from "react";
import { trackEvent } from "@/lib/analytics";
import { getClientAPIBase } from "@/lib/api";

const REASONS = [
  { value: "malware", label: "malicious code or backdoor" },
  { value: "tag_tampering", label: "tag moved / force-pushed sha" },
  { value: "typosquatting", label: "typosquatting / impersonation" },
  { value: "broken_manifest", label: "broken or misparsed package.blood" },
  { value: "license_violation", label: "license or takedown issue" },
  { value: "other", label: "other" },
];

export function ReportDialog({
  canonicalCoord,
  versionRef,
  commitSHA,
}: {
  canonicalCoord: string;
  versionRef: string;
  commitSHA: string;
}) {
  const dialogRef = useRef<HTMLDialogElement>(null);
  const titleId = useId();
  const [reason, setReason] = useState("malware");
  const [reporterEmail, setReporterEmail] = useState("");
  const [details, setDetails] = useState("");
  const [status, setStatus] = useState<"idle" | "submitting" | "sent" | "error">("idle");
  const [message, setMessage] = useState("");

  useEffect(() => {
    const dialog = dialogRef.current;
    if (!dialog || "closedBy" in HTMLDialogElement.prototype) return;

    const outside = (e: PointerEvent) => {
      const r = dialog.getBoundingClientRect();
      return e.clientX < r.left || e.clientX > r.right || e.clientY < r.top || e.clientY > r.bottom;
    };
    let pressedOutside = false;
    const onDown = (e: PointerEvent) => {
      pressedOutside = outside(e);
    };
    const onUp = (e: PointerEvent) => {
      if (pressedOutside && outside(e)) dialog.close();
    };
    dialog.addEventListener("pointerdown", onDown);
    dialog.addEventListener("pointerup", onUp);
    return () => {
      dialog.removeEventListener("pointerdown", onDown);
      dialog.removeEventListener("pointerup", onUp);
    };
  }, []);

  const openModal = () => {
    setStatus("idle");
    setMessage("");
    dialogRef.current?.showModal();
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setStatus("submitting");
    setMessage("");
    try {
      const res = await fetch(`${getClientAPIBase()}/v1/reports`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          canonical_coord: canonicalCoord,
          version_ref: versionRef,
          commit_sha: commitSHA,
          reason,
          reporter_email: reporterEmail.trim(),
          details,
        }),
      });
      if (!res.ok) {
        const errBody = await res.json().catch(() => null);
        setStatus("error");
        setMessage(errBody?.error?.message || `request failed (${res.status}).`);
        return;
      }
      setStatus("sent");
      trackEvent("report_package", {
        canonical_coord: canonicalCoord,
        reason,
      });
      setMessage("report recorded for maintainer triage.");
      setReporterEmail("");
      setDetails("");
    } catch {
      setStatus("error");
      setMessage("could not reach the bloodpkg api.");
    }
  };

  return (
    <>
      <button type="button" className="btn btn-danger btn-sm" onClick={openModal}>
        report package
      </button>

      <dialog
        ref={dialogRef}
        className="modal"
        aria-labelledby={titleId}
        {...({ closedby: "any" } as Record<string, string>)}
      >
        <div className="modal-body">
          <div className="modal-head">
            <h2 id={titleId}>report package</h2>
            <button
              type="button"
              className="btn btn-sm"
              onClick={() => dialogRef.current?.close()}
              aria-label="Close dialog"
            >
              close
            </button>
          </div>

          <p className="small dim" style={{ margin: 0 }}>
            target: <code className="mono">{canonicalCoord}</code>
            {commitSHA ? (
              <>
                {" "}
                @ <code>{commitSHA.slice(0, 10)}</code>
              </>
            ) : null}
          </p>

          {status === "sent" ? (
            <div className="note-line note-ok">{message}</div>
          ) : (
            <form onSubmit={handleSubmit} className="stack">
              <div className="field">
                <label htmlFor="report-reason">reason</label>
                <select
                  id="report-reason"
                  className="select"
                  value={reason}
                  onChange={(e) => setReason(e.target.value)}
                  autoFocus
                >
                  {REASONS.map((r) => (
                    <option key={r.value} value={r.value}>
                      {r.label}
                    </option>
                  ))}
                </select>
              </div>
              <div className="field">
                <label htmlFor="report-email">email (optional, private - never shown publicly)</label>
                <input
                  id="report-email"
                  type="email"
                  className="input"
                  maxLength={254}
                  autoComplete="email"
                  placeholder="you@example.com"
                  value={reporterEmail}
                  onChange={(e) => setReporterEmail(e.target.value)}
                />
              </div>
              <div className="field">
                <label htmlFor="report-details">details (optional, max 2,000 chars)</label>
                <textarea
                  id="report-details"
                  className="textarea"
                  rows={4}
                  maxLength={2000}
                  placeholder="describe suspicious behavior, moved tag, or parsing issue..."
                  value={details}
                  onChange={(e) => setDetails(e.target.value)}
                />
              </div>
              {status === "error" && <div className="note-line note-high">{message}</div>}
              <div className="modal-actions">
                <button type="button" className="btn" onClick={() => dialogRef.current?.close()}>
                  cancel
                </button>
                <button type="submit" className="btn btn-primary" disabled={status === "submitting"}>
                  {status === "submitting" ? "submitting..." : "submit report"}
                </button>
              </div>
            </form>
          )}
        </div>
      </dialog>
    </>
  );
}
