export function xmlEscape(raw: string): string {
  return raw
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;")
    .replaceAll("'", "&apos;");
}

export interface AtomEntry {
  id: string;
  title: string;
  href: string;
  updated: string;
  summary: string;
}

export function renderAtomFeed({
  title,
  subtitle,
  selfUrl,
  alternateUrl,
  updated,
  entries,
}: {
  title: string;
  subtitle: string;
  selfUrl: string;
  alternateUrl: string;
  updated: string;
  entries: AtomEntry[];
}): string {
  const body = entries
    .map(
      (e) => `  <entry>
    <id>${xmlEscape(e.id)}</id>
    <title>${xmlEscape(e.title)}</title>
    <link rel="alternate" type="text/html" href="${xmlEscape(e.href)}"/>
    <updated>${xmlEscape(e.updated)}</updated>
    <summary>${xmlEscape(e.summary)}</summary>
  </entry>`,
    )
    .join("\n");

  return `<?xml version="1.0" encoding="utf-8"?>
<feed xmlns="http://www.w3.org/2005/Atom">
  <id>${xmlEscape(selfUrl)}</id>
  <title>${xmlEscape(title)}</title>
  <subtitle>${xmlEscape(subtitle)}</subtitle>
  <link rel="self" type="application/atom+xml" href="${xmlEscape(selfUrl)}"/>
  <link rel="alternate" type="text/html" href="${xmlEscape(alternateUrl)}"/>
  <updated>${xmlEscape(updated)}</updated>
${body}
</feed>
`;
}
