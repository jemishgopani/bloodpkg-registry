"use client";

import ReactMarkdown from "react-markdown";
import remarkGfm from "remark-gfm";

function sanitizeUrl(url: string): string {
  if (!url) return "";
  if (url.startsWith("#")) return url;
  try {
    const parsed = new URL(url);
    if (parsed.protocol === "https:" || parsed.protocol === "http:" || parsed.protocol === "mailto:") {
      return parsed.toString();
    }
    return "";
  } catch {
    return "";
  }
}

/**
 * XSS-hardened README renderer:
 * - skipHtml prevents arbitrary raw HTML tags from executing or injecting markup.
 * - urlTransform allows only http:, https:, mailto:, and fragment links.
 */
export function SafeMarkdown({ content }: { content: string }) {
  return (
    <div className="markdown">
      <ReactMarkdown
        remarkPlugins={[remarkGfm]}
        skipHtml
        urlTransform={sanitizeUrl}
        components={{
          a: ({ href, children }) => (
            <a href={href} target="_blank" rel="noopener noreferrer nofollow">
              {children}
            </a>
          ),
          // Demote README headings by one level so package pages keep strictly one <h1>.
          h1: ({ children }) => <h2 className="md-h1">{children}</h2>,
          h2: ({ children }) => <h3 className="md-h2">{children}</h3>,
          h3: ({ children }) => <h4 className="md-h3">{children}</h4>,
          h4: ({ children }) => <h5 className="md-h4">{children}</h5>,
          h5: ({ children }) => <h6 className="md-h5">{children}</h6>,
        }}
      >
        {content}
      </ReactMarkdown>
    </div>
  );
}
