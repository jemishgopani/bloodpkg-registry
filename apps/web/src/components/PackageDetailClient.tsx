"use client";

import Link from "next/link";
import { useState } from "react";
import {
  capsModeLabel,
  getClientAPIBase,
  type DependentSummary,
  type PackageDetail,
  type TagMutation,
  type VersionDiff,
  type VersionRecord,
} from "@/lib/api";
import { BloodManifest } from "./BloodManifest";
import { SafeMarkdown } from "./SafeMarkdown";
import { CapsModeBadge } from "./TrustBadges";

type TabKey = "overview" | "caps" | "versions" | "deps";

export function PackageDetailClient({
  pkg,
  versions,
  mutations,
  dependents,
}: {
  pkg: PackageDetail;
  versions: VersionRecord[];
  mutations: TagMutation[];
  dependents: DependentSummary[];
}) {
  const [tab, setTab] = useState<TabKey>("overview");
  const latest = pkg.latest_detail;
  const [fromRef, setFromRef] = useState(versions[1]?.git_ref ?? versions[0]?.git_ref ?? "");
  const [toRef, setToRef] = useState(versions[0]?.git_ref ?? "");
  const [diff, setDiff] = useState<VersionDiff | null>(null);
  const [diffErr, setDiffErr] = useState("");
  const [diffLoading, setDiffLoading] = useState(false);

  const runDiff = async () => {
    if (!fromRef || !toRef) return;
    setDiffLoading(true);
    setDiffErr("");
    try {
      const sub = pkg.subpath ? `&subpath=${encodeURIComponent(pkg.subpath)}` : "";
      const url = `${getClientAPIBase()}/v1/packages/${encodeURIComponent(pkg.source_host)}/${encodeURIComponent(pkg.owner)}/${encodeURIComponent(pkg.repo)}/diff?from=${encodeURIComponent(fromRef)}&to=${encodeURIComponent(toRef)}${sub}`;
      const res = await fetch(url);
      if (!res.ok) {
        const b = await res.json().catch(() => null);
        setDiffErr(b?.error?.message || `diff failed (${res.status})`);
        setDiff(null);
      } else {
        setDiff((await res.json()) as VersionDiff);
      }
    } catch {
      setDiffErr("unable to reach the diff endpoint.");
    } finally {
      setDiffLoading(false);
    }
  };

  const tabs: Array<{ id: TabKey; label: string }> = [
    { id: "overview", label: "overview" },
    { id: "caps", label: "caps & ffi" },
    { id: "versions", label: `versions (${versions.length})` },
    { id: "deps", label: `deps (${latest?.dependencies.length ?? 0})` },
  ];

  return (
    <div>
      <div className="tablist" role="tablist" aria-label="Package details">
        {tabs.map((t) => (
          <button
            key={t.id}
            type="button"
            role="tab"
            id={`tab-${t.id}`}
            aria-selected={tab === t.id}
            className="tab-btn"
            onClick={() => setTab(t.id)}
          >
            {t.label}
          </button>
        ))}
      </div>

      {tab === "overview" && (
        <div role="tabpanel" aria-labelledby="tab-overview" className="stack-lg">
          {latest?.doc_warnings && latest.doc_warnings.length > 0 && (
            <div className="note-line note-warn stack" style={{ gap: "0.35rem" }}>
              <span className="bp-heading" style={{ fontSize: "0.92rem" }}>manifest notice</span>
              {latest.doc_warnings.map((w, i) => (
                <div key={i}>{w}</div>
              ))}
            </div>
          )}

          {latest?.raw_manifest && (
            <div className="stack" style={{ gap: "0.6rem" }}>
              <div style={{ display: "flex", flexWrap: "wrap", justifyContent: "space-between", gap: "0.5rem", borderBlockEnd: "1px solid var(--bp-rule-soft)", paddingBlockEnd: "0.35rem" }}>
                <span className="bp-heading" style={{ fontSize: "0.98rem" }}>package.blood</span>
                <span className="small dim mono">sha256 {latest.manifest_sha256.slice(0, 16)}…</span>
              </div>
              <BloodManifest source={latest.raw_manifest} />
            </div>
          )}

          {pkg.readme_markdown ? (
            <div className="stack" style={{ gap: "0.4rem", borderBlockStart: "1px solid var(--bp-rule)", paddingBlockStart: "1.25rem" }}>
              <span className="bp-cue">{pkg.readme_path || "README.md"}</span>
              <SafeMarkdown content={pkg.readme_markdown} />
            </div>
          ) : (
            <p className="bp-cue">
              no readme found at this package root - inspect the{" "}
              <a href={pkg.repo_url} target="_blank" rel="noreferrer" className="bp-text-link">
                source repository ↗
              </a>
            </p>
          )}
        </div>
      )}

      {tab === "caps" && (
        <div role="tabpanel" aria-labelledby="tab-caps" className="stack-lg">
          <div className="stack">
            <div style={{ display: "flex", flexWrap: "wrap", alignItems: "center", gap: "0.65rem" }}>
              <span className="bp-heading" style={{ fontSize: "1rem" }}>declared caps mode</span>
              {latest ? <CapsModeBadge mode={latest.caps_mode} hasFFI={latest.has_ffi} /> : <span className="dim">unknown</span>}
            </div>
            {latest?.caps_mode === "omitted_all_local_none_fetched" && (
              <div className="note-line note-warn">
                the <code>caps</code> field is omitted in <code>package.blood</code> - allows <strong>all</strong> host
                capabilities locally and <strong>none</strong> when fetched as a dependency.
              </div>
            )}
            {latest?.caps_mode === "empty_restricted" && latest.has_ffi && (
              <div className="note-line note-high">
                declares <code>caps: []</code> (no Blood host capabilities) yet compiles native C/Obj-C/Win32 sources or
                links system libraries via <code>ffi</code>.
              </div>
            )}

            <div className="field">
              <label>runtime capabilities (caps)</label>
              <div className="badge-row">
                {latest && latest.runtime_caps.length > 0 ? (
                  latest.runtime_caps.map((c) => (
                    <span key={c} className="bp-stamp bp-stamp-cap">
                      .{c}
                    </span>
                  ))
                ) : (
                  <span className="dim small">
                    {latest?.caps_mode === "empty_restricted" ? "none declared (caps: [])" : "none listed"}
                  </span>
                )}
              </div>
            </div>

            <div className="field">
              <label>test-only capabilities (test_caps)</label>
              <div className="badge-row">
                {latest && latest.test_caps.length > 0 ? (
                  latest.test_caps.map((c) => (
                    <span key={c} className="bp-stamp bp-stamp-soft">
                      .{c}
                    </span>
                  ))
                ) : (
                  <span className="dim small">none declared</span>
                )}
              </div>
            </div>
          </div>

          <div className="stack" style={{ borderBlockStart: "1px solid var(--bp-rule)", paddingBlockStart: "1.25rem" }}>
            <span className="bp-heading" style={{ fontSize: "1rem" }}>native ffi</span>
            {latest?.has_ffi ? (
              <div className="stack">
                {latest.ffi_summary.platforms && latest.ffi_summary.platforms.length > 0 && (
                  <div className="field">
                    <label>platforms</label>
                    <div className="badge-row">
                      {latest.ffi_summary.platforms.map((p) => (
                        <span key={p} className="bp-stamp bp-stamp-soft">{p}</span>
                      ))}
                    </div>
                  </div>
                )}
                {latest.ffi_summary.symbols && latest.ffi_summary.symbols.length > 0 && (
                  <div className="field">
                    <label>symbols</label>
                    <div className="badge-row">
                      {latest.ffi_summary.symbols.map((s) => (
                        <span key={s} className="bp-stamp bp-stamp-warn" style={{ textTransform: "none" }}>{s}</span>
                      ))}
                    </div>
                  </div>
                )}
                {latest.ffi_summary.frameworks && latest.ffi_summary.frameworks.length > 0 && (
                  <div className="field">
                    <label>frameworks</label>
                    <div className="small mono muted">{latest.ffi_summary.frameworks.join(", ")}</div>
                  </div>
                )}
                {latest.ffi_summary.libs && latest.ffi_summary.libs.length > 0 && (
                  <div className="field">
                    <label>libraries</label>
                    <div className="small mono muted">{latest.ffi_summary.libs.join(", ")}</div>
                  </div>
                )}
                {latest.ffi_summary.c_sources && latest.ffi_summary.c_sources.length > 0 && (
                  <div className="field">
                    <label>native sources</label>
                    <div className="small mono muted">{latest.ffi_summary.c_sources.join(", ")}</div>
                  </div>
                )}
              </div>
            ) : (
              <span className="dim small">no ffi block declared in package.blood.</span>
            )}
          </div>

          {latest && latest.grants.length > 0 && (
            <div className="stack" style={{ borderBlockStart: "1px solid var(--bp-rule)", paddingBlockStart: "1.25rem" }}>
              <span className="bp-heading" style={{ fontSize: "1rem" }}>transitive grants</span>
              {latest.grants.map((g, i) => (
                <div key={i} className="small mono muted">
                  via [{g.via.join(" → ")}] caps=[{g.caps.map((c) => `.${c}`).join(", ")}]
                  {g.allow_ffi ? " allow_ffi=true" : ""}
                  {g.allow_callbacks ? " allow_callbacks=true" : ""}
                </div>
              ))}
            </div>
          )}
        </div>
      )}

      {tab === "versions" && (
        <div role="tabpanel" aria-labelledby="tab-versions" className="stack-lg">
          {mutations.length > 0 && (
            <div className="note-line note-high stack" style={{ gap: "0.35rem" }}>
              <strong>tag mutation history ({mutations.length})</strong>
              {mutations.map((m) => (
                <div key={m.id} className="mono small">
                  {m.git_ref}: {m.previous_sha.slice(0, 10)} → {m.new_sha.slice(0, 10)} ({new Date(m.detected_at).toISOString().slice(0, 10)})
                </div>
              ))}
            </div>
          )}

          {versions.length >= 2 && (
            <div className="stack">
              <span className="bp-cue">compare two refs for capability or ffi escalations.</span>
              <div style={{ display: "flex", flexWrap: "wrap", gap: "0.5rem", alignItems: "center" }}>
                <select className="select" style={{ inlineSize: "auto" }} value={fromRef} onChange={(e) => setFromRef(e.target.value)} aria-label="From ref">
                  {versions.map((v) => (
                    <option key={`f-${v.git_ref}`} value={v.git_ref}>
                      {v.git_ref} ({v.resolved_commit_sha.slice(0, 8)})
                    </option>
                  ))}
                </select>
                <span className="dim">→</span>
                <select className="select" style={{ inlineSize: "auto" }} value={toRef} onChange={(e) => setToRef(e.target.value)} aria-label="To ref">
                  {versions.map((v) => (
                    <option key={`t-${v.git_ref}`} value={v.git_ref}>
                      {v.git_ref} ({v.resolved_commit_sha.slice(0, 8)})
                    </option>
                  ))}
                </select>
                <button type="button" className="btn btn-primary btn-sm" onClick={runDiff} disabled={diffLoading}>
                  {diffLoading ? "diffing..." : "compare"}
                </button>
              </div>
              {diffErr && <div className="note-line note-high">{diffErr}</div>}
              {diff && (
                <div className={`note-line ${diff.escalated ? "note-high" : "note-ok"} stack`} style={{ gap: "0.3rem" }}>
                  <strong>{diff.escalated ? "capability / ffi escalation detected" : "no capability escalation"}</strong>
                  <div className="small mono">
                    {capsModeLabel(diff.from_caps_mode)} → {capsModeLabel(diff.to_caps_mode)}
                  </div>
                  {diff.caps_added.length > 0 && <div className="small">added caps: {diff.caps_added.map((c) => `.${c}`).join(", ")}</div>}
                  {diff.caps_removed.length > 0 && <div className="small">removed caps: {diff.caps_removed.map((c) => `.${c}`).join(", ")}</div>}
                  {diff.escalation_notes.map((n, i) => (
                    <div key={i} className="small">▸ {n}</div>
                  ))}
                </div>
              )}
            </div>
          )}

          <div className="table-wrapper" tabIndex={0} role="region" aria-labelledby="versions-table-caption">
            <table className="data-table">
              <caption id="versions-table-caption" className="sr-only">
                Indexed versions and commit SHAs
              </caption>
              <thead>
                <tr>
                  <th>ref</th>
                  <th>commit sha</th>
                  <th>caps</th>
                  <th>ffi</th>
                  <th>parser</th>
                  <th>status</th>
                </tr>
              </thead>
              <tbody>
                {versions.map((v) => (
                  <tr key={v.id}>
                    <th>{v.git_ref}</th>
                    <td data-label="commit sha" className="mono muted">{v.resolved_commit_sha.slice(0, 12)}</td>
                    <td data-label="caps"><CapsModeBadge mode={v.caps_mode} hasFFI={v.has_ffi} /></td>
                    <td data-label="ffi">{v.has_ffi ? "yes" : "no"}</td>
                    <td data-label="parser">{v.parse_status}</td>
                    <td data-label="status">
                      {v.is_tag_mutated ? (
                        <span className="bp-stamp bp-stamp-high">tag moved</span>
                      ) : v.is_yanked ? (
                        <span className="bp-stamp bp-stamp-warn">yanked</span>
                      ) : (
                        <span className="bp-stamp bp-stamp-pure">ok</span>
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      )}

      {tab === "deps" && (
        <div role="tabpanel" aria-labelledby="tab-deps" className="stack-lg">
          <div className="table-wrapper" tabIndex={0} role="region" aria-labelledby="deps-table-caption">
            <table className="data-table">
              <caption id="deps-table-caption" className="sr-only">
                Declared dependencies for latest version
              </caption>
              <thead>
                <tr>
                  <th>dependency</th>
                  <th>scope</th>
                  <th>source</th>
                  <th>granted caps</th>
                </tr>
              </thead>
              <tbody>
                {latest && latest.dependencies.length > 0 ? (
                  latest.dependencies.map((d, i) => (
                    <tr key={`${d.scope}-${d.dep_name}-${i}`}>
                      <th>{d.dep_name}</th>
                      <td data-label="scope" className="muted">{d.scope}</td>
                      <td data-label="source" className="mono muted">
                        {d.source_kind}
                        {d.dep_ref ? ` @ ${d.dep_ref.slice(0, 10)}` : ""}
                      </td>
                      <td data-label="granted caps" className="mono">
                        {d.granted_caps.length > 0
                          ? d.granted_caps.map((c) => `.${c}`).join(", ")
                          : capsModeLabel(d.caps_mode).toLowerCase()}
                      </td>
                    </tr>
                  ))
                ) : (
                  <tr>
                    <td colSpan={4} className="dim">no dependencies declared in package.blood.</td>
                  </tr>
                )}
              </tbody>
            </table>
          </div>

          <div className="stack" style={{ borderBlockStart: "1px solid var(--bp-rule)", paddingBlockStart: "1.25rem" }}>
            <span className="bp-heading" style={{ fontSize: "1rem" }}>used by ({dependents.length})</span>
            {dependents.length > 0 ? (
              <div className="chip-row" style={{ marginBlockStart: 0 }}>
                {dependents.map((dep) => (
                  <Link
                    key={dep.canonical_coord}
                    href={`/p/github/${encodeURIComponent(dep.owner)}/${encodeURIComponent(dep.repo)}${dep.subpath ? `?subpath=${encodeURIComponent(dep.subpath)}` : ""}`}
                    className="chip"
                  >
                    {dep.manifest_name} <span className="dim">({dep.dep_scope})</span>
                  </Link>
                ))}
              </div>
            ) : (
              <span className="dim small">no indexed dependents yet.</span>
            )}
          </div>
        </div>
      )}
    </div>
  );
}
