"use client";

import { useState } from "react";
import { trackEvent } from "@/lib/analytics";
import { getClientAPIBase } from "@/lib/api";

export function SubmitForm() {
  const [repoURL, setRepoURL] = useState("");
  const [subpath, setSubpath] = useState("");
  const [email, setEmail] = useState("");
  const [note, setNote] = useState("");
  const [status, setStatus] = useState<"idle" | "submitting" | "ok" | "err">("idle");
  const [message, setMessage] = useState("");

  const onSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setStatus("submitting");
    setMessage("");
    const trimmedEmail = email.trim();
    try {
      const res = await fetch(`${getClientAPIBase()}/v1/submissions`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({
          repo_url: repoURL.trim(),
          subpath: subpath.trim(),
          email: trimmedEmail,
          note: note.trim(),
        }),
      });
      const body = await res.json().catch(() => null);
      if (!res.ok) {
        setStatus("err");
        setMessage(body?.error?.message || `submission failed (${res.status}).`);
        return;
      }
      setStatus("ok");
      trackEvent("submit_package", {
        has_subpath: Boolean(subpath.trim()),
        email_queued: Boolean(body?.email_queued),
      });
      const emailNote = body?.email_queued
        ? " a confirmation email has been sent."
        : trimmedEmail
          ? " submission saved, though the confirmation email could not be sent right now."
          : "";
      setMessage(`queued ${body?.canonical_coord || repoURL.trim()} for indexing.${emailNote}`);
      setRepoURL("");
      setSubpath("");
      setEmail("");
      setNote("");
    } catch {
      setStatus("err");
      setMessage("could not reach the bloodpkg api server.");
    }
  };

  return (
    <form onSubmit={onSubmit} className="stack" style={{ maxInlineSize: "620px" }}>
      <div className="field">
        <label htmlFor="repo-url">github url or coordinate</label>
        <input
          id="repo-url"
          className="input"
          required
          placeholder="https://github.com/owner/repo or github:owner/repo"
          value={repoURL}
          onChange={(e) => setRepoURL(e.target.value)}
        />
      </div>
      <div className="field">
        <label htmlFor="subpath">subpath (optional, for monorepos)</label>
        <input
          id="subpath"
          className="input"
          placeholder="pkg/my_lib"
          value={subpath}
          onChange={(e) => setSubpath(e.target.value)}
        />
      </div>
      <div className="field">
        <label htmlFor="email">email (optional, for submission confirmation)</label>
        <input
          id="email"
          type="email"
          className="input"
          maxLength={254}
          autoComplete="email"
          placeholder="you@example.com"
          value={email}
          onChange={(e) => setEmail(e.target.value)}
        />
      </div>
      <div className="field">
        <label htmlFor="note">note (optional)</label>
        <textarea
          id="note"
          className="textarea"
          rows={3}
          maxLength={500}
          placeholder="what does this blood package do?"
          value={note}
          onChange={(e) => setNote(e.target.value)}
        />
      </div>
      {status === "ok" && <div className="note-line note-ok">{message}</div>}
      {status === "err" && <div className="note-line note-high">{message}</div>}
      <div>
        <button type="submit" className="btn btn-primary" disabled={status === "submitting"}>
          {status === "submitting" ? "queueing..." : "submit for indexing"}
        </button>
      </div>
    </form>
  );
}
