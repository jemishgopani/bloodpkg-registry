"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";

export function AdminLoginForm() {
  const router = useRouter();
  const [step, setStep] = useState<"email" | "code">("email");
  const [email, setEmail] = useState("");
  const [code, setCode] = useState("");
  const [busy, setBusy] = useState(false);
  const [notice, setNotice] = useState("");
  const [error, setError] = useState("");

  const requestCode = async (e: React.FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setError("");
    setNotice("");
    try {
      const res = await fetch("/api/admin/auth/request", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ email }),
      });
      const data = await res.json().catch(() => null);
      if (!res.ok) {
        setError(data?.error?.message || `request failed (${res.status})`);
        return;
      }
      setNotice(data?.message || "If this email is allowlisted, a 6-digit code has been sent.");
      setStep("code");
    } catch {
      setError("could not reach the authentication endpoint.");
    } finally {
      setBusy(false);
    }
  };

  const verifyCode = async (e: React.FormEvent) => {
    e.preventDefault();
    setBusy(true);
    setError("");
    try {
      const res = await fetch("/api/admin/auth/verify", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ email, code }),
      });
      const data = await res.json().catch(() => null);
      if (!res.ok) {
        setError(data?.error?.message || "invalid or expired sign-in code");
        return;
      }
      router.replace("/admin");
      router.refresh();
    } catch {
      setError("could not reach the authentication endpoint.");
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="install-card" style={{ maxInlineSize: "420px" }}>
      <div className="stack" style={{ gap: "0.35rem" }}>
        <span className="bp-stamp" style={{ inlineSize: "fit-content" }}>admin access</span>
        <h1 className="bp-heading" style={{ fontSize: "1.45rem" }}>SIGN IN</h1>
        <p className="small muted" style={{ margin: 0 }}>
          restricted to allowlisted admin emails. we send a single-use 6-digit code via email.
        </p>
      </div>

      {notice && <div className="note-line note-info small">{notice}</div>}
      {error && <div className="note-line note-high small">{error}</div>}

      {step === "email" ? (
        <form onSubmit={requestCode} className="stack">
          <div className="field">
            <label htmlFor="admin-email">admin email</label>
            <input
              id="admin-email"
              type="email"
              className="input"
              required
              autoComplete="email"
              placeholder="you@bloodpkg.com"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
            />
          </div>
          <button type="submit" className="btn btn-primary" disabled={busy}>
            {busy ? "sending code..." : "send login code"}
          </button>
        </form>
      ) : (
        <form onSubmit={verifyCode} className="stack">
          <div className="field">
            <label htmlFor="admin-code">6-digit code sent to {email}</label>
            <input
              id="admin-code"
              type="text"
              inputMode="numeric"
              pattern="[0-9]{6}"
              maxLength={6}
              className="input mono"
              required
              autoComplete="one-time-code"
              placeholder="000000"
              style={{ letterSpacing: "0.28em", fontSize: "1.1rem" }}
              value={code}
              onChange={(e) => setCode(e.target.value.replace(/\D/g, "").slice(0, 6))}
            />
          </div>
          <div style={{ display: "flex", gap: "0.5rem" }}>
            <button type="submit" className="btn btn-primary" style={{ flex: 1 }} disabled={busy || code.length !== 6}>
              {busy ? "verifying..." : "verify & enter"}
            </button>
            <button
              type="button"
              className="btn"
              onClick={() => {
                setStep("email");
                setCode("");
                setError("");
                setNotice("");
              }}
            >
              back
            </button>
          </div>
        </form>
      )}
    </div>
  );
}
