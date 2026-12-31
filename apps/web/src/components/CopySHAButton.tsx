"use client";

import { useState } from "react";
import { trackEvent } from "@/lib/analytics";

export function CopySHAButton({ sha, showShortSHA = true }: { sha: string; showShortSHA?: boolean }) {
  const [copied, setCopied] = useState(false);

  const onCopy = async () => {
    try {
      await navigator.clipboard.writeText(sha);
      trackEvent("copy_commit_sha");
      setCopied(true);
      setTimeout(() => setCopied(false), 1500);
    } catch {
      setCopied(false);
    }
  };

  return (
    <span className="sha-inline">
      {showShortSHA && (
        <code className="mono" title={sha}>
          {sha.slice(0, 12)}
        </code>
      )}
      <button
        type="button"
        className={`sha-copy-btn${copied ? " copied" : ""}`}
        onClick={onCopy}
        aria-label="Copy full 40-character commit SHA"
      >
        {copied ? "copied" : "copy sha"}
      </button>
    </span>
  );
}
