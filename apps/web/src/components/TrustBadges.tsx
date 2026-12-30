import { type CapsMode, type TrustFlag } from "@/lib/api";

export function CapsModeBadge({ mode, hasFFI }: { mode: CapsMode; hasFFI?: boolean }) {
  if (mode === "empty_restricted" && hasFFI) {
    return <span className="bp-stamp bp-stamp-high">caps:[] + ffi</span>;
  }
  if (mode === "empty_restricted") {
    return <span className="bp-stamp bp-stamp-pure">pure</span>;
  }
  if (mode === "omitted_all_local_none_fetched") {
    return <span className="bp-stamp bp-stamp-warn">caps omitted</span>;
  }
  if (mode === "parse_failed") {
    return <span className="bp-stamp bp-stamp-high">parse failed</span>;
  }
  return <span className="bp-stamp bp-stamp-info">explicit caps</span>;
}

export function TrustFlagBadge({ flag }: { flag: TrustFlag }) {
  const cls =
    flag.severity === "high"
      ? "bp-stamp bp-stamp-high"
      : flag.severity === "warning"
        ? "bp-stamp bp-stamp-warn"
        : "bp-stamp bp-stamp-soft";
  return (
    <span className={cls} title={flag.message}>
      {flag.code.replaceAll("_", " ")}
    </span>
  );
}
