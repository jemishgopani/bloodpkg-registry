import Link from "next/link";
import { SubmitForm } from "@/components/SubmitForm";

export const metadata = {
  title: "submit",
  description:
    "submit a public github repository containing package.blood for indexing on bloodpkg.com.",
};

export default function SubmitPage() {
  return (
    <section className="bp-band bp-band-last" style={{ paddingBlockStart: "2.5rem" }}>
      <div className="bp-rail">
        <h1 className="bp-heading">SUBMIT</h1>
        <p className="bp-rail-copy">
          point the crawler at a public github repository containing <code>package.blood</code>, or pass a monorepo
          subpath like <code>pkg/my_lib</code>.
        </p>
        <div className="stack" style={{ gap: "0.45rem" }}>
          <span className="bp-cue">accepted formats</span>
          <div className="small dim mono" style={{ lineHeight: 1.65 }}>
            <div>https://github.com/owner/repo</div>
            <div>github:owner/repo</div>
            <div>github:owner/repo//subpath</div>
          </div>
        </div>
        <p className="bp-rail-copy">
          repositories are queued for indexing, resolved to their latest git tag or default branch commit sha, and
          parsed without executing code.
        </p>
        <Link href="/docs#security" className="bp-rail-link">
          how indexing works ↗
        </Link>
      </div>
      <div className="stack-lg">
        <SubmitForm />
        <div className="note-line note-info" style={{ maxInlineSize: "620px" }}>
          <strong>requirements:</strong> repository must be public on <code>github.com</code> and contain a{" "}
          <code>package.blood</code> file at the root (or specified subpath). submissions are rate-limited to prevent
          abuse.
        </div>
      </div>
    </section>
  );
}
