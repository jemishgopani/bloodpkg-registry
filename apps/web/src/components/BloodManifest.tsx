import type { ReactNode } from "react";

/**
 * Pure React JSX highlighter for Blood package.blood manifests using blood-lang.org's token palette.
 * Never uses dangerouslySetInnerHTML.
 */
function highlightLine(line: string, lineIdx: number): ReactNode[] {
  const trimmed = line.trimStart();
  if (trimmed.startsWith("//")) {
    return [<span key={`${lineIdx}-c`} className="tk-c">{line}</span>];
  }

  const out: ReactNode[] = [];
  const regex = /("(?:\\.|[^"\\])*")|(\/\/.*$)|(\b(?:Package|Workspace|Dep|Grant|Ffi|Link|true|false)\b)|(\.[A-Z][A-Za-z0-9_]*)|(\b[a-z_][a-z0-9_]*\s*)(?=:)|([{}[\],:])/g;
  let last = 0;
  let match: RegExpExecArray | null;
  let k = 0;

  while ((match = regex.exec(line)) !== null) {
    if (match.index > last) {
      out.push(line.slice(last, match.index));
    }
    const [full, str, comment, kw, variant, field, punct] = match;
    if (str) out.push(<span key={`${lineIdx}-${k++}`} className="tk-s">{full}</span>);
    else if (comment) out.push(<span key={`${lineIdx}-${k++}`} className="tk-c">{full}</span>);
    else if (kw) out.push(<span key={`${lineIdx}-${k++}`} className="tk-k">{full}</span>);
    else if (variant) out.push(<span key={`${lineIdx}-${k++}`} className="tk-t">{full}</span>);
    else if (field) out.push(<span key={`${lineIdx}-${k++}`} className="tk-f">{full}</span>);
    else if (punct) out.push(<span key={`${lineIdx}-${k++}`} className="tk-p">{full}</span>);
    else out.push(full);
    last = match.index + full.length;
  }
  if (last < line.length) {
    out.push(line.slice(last));
  }
  return out;
}

export function BloodManifest({ source }: { source: string }) {
  const lines = source.split("\n");
  return (
    <pre className="manifest-code">
      <code>
        {lines.map((line, i) => (
          <span key={i}>
            {highlightLine(line, i)}
            {i < lines.length - 1 ? "\n" : ""}
          </span>
        ))}
      </code>
    </pre>
  );
}
