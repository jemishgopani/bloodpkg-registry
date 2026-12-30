"use client";

import { useState } from "react";
import { CopyCommand } from "./CopyCommand";

export function InstallTabs({
  shaCommand,
  tagCommand,
  isOfficial,
}: {
  shaCommand: string;
  tagCommand: string;
  isOfficial: boolean;
}) {
  const hasBoth = Boolean(shaCommand && tagCommand && shaCommand !== tagCommand);
  const [mode, setMode] = useState<"sha" | "tag">(shaCommand ? "sha" : "tag");

  if (!hasBoth) {
    return <CopyCommand command={shaCommand || tagCommand} />;
  }

  return (
    <div className="stack" style={{ gap: "0.75rem" }}>
      <div
        className="tablist"
        role="tablist"
        aria-label="Install mode"
        style={{ marginBlockEnd: 0, gap: "1.25rem" }}
      >
        <button
          type="button"
          role="tab"
          aria-selected={mode === "sha"}
          className="tab-btn"
          style={{ fontSize: "0.86rem", paddingBlock: "0.2rem 0.45rem" }}
          onClick={() => setMode("sha")}
        >
          SHA PINNED
        </button>
        <button
          type="button"
          role="tab"
          aria-selected={mode === "tag"}
          className="tab-btn"
          style={{ fontSize: "0.86rem", paddingBlock: "0.2rem 0.45rem" }}
          onClick={() => setMode("tag")}
        >
          {isOfficial ? "FIRST-PARTY" : "TAG / REF"}
        </button>
      </div>
      <CopyCommand command={mode === "sha" ? shaCommand : tagCommand} />
    </div>
  );
}
