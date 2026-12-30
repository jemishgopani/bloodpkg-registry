"use client";

import { useState } from "react";
import { trackEvent } from "@/lib/analytics";

function splitInstallCommand(command: string): { verb: string; target: string; ref: string | null } {
  const m = command.match(/^(blood pkg add)\s+(\S+?)(@[0-9a-f]{20,40})?$/i);
  if (!m) return { verb: command, target: "", ref: null };
  return { verb: m[1], target: m[2], ref: m[3] ?? null };
}

export function CopyCommand({ label, command }: { label?: string; command: string }) {
  const [copied, setCopied] = useState(false);
  const { verb, target, ref } = splitInstallCommand(command);

  const onCopy = async () => {
    try {
      await navigator.clipboard.writeText(command);
      trackEvent("copy_install_command", {
        pinned_sha: ref !== null,
      });
      setCopied(true);
      setTimeout(() => setCopied(false), 1800);
    } catch {
      setCopied(false);
    }
  };

  return (
    <div className="field">
      {label && <label>{label}</label>}
      <div className="cmd-box">
        <pre className="cmd-code" aria-label={command}>
          {target ? (
            <>
              <span className="cmd-verb">{verb}</span>
              <span className="cmd-target">{target}</span>
              {ref && <span className="cmd-sha">{ref}</span>}
            </>
          ) : (
            <span>{command}</span>
          )}
        </pre>
        <button type="button" className={`cmd-copy${copied ? " copied" : ""}`} onClick={onCopy}>
          {copied ? "copied command ✓" : "copy install command"}
        </button>
      </div>
    </div>
  );
}
