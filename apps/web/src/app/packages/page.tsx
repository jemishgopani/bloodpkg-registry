import type { Metadata } from "next";
import Link from "next/link";
import { PackageCard } from "@/components/PackageCard";
import { fetchPackages } from "@/lib/api";
import { buildPageMetadata } from "@/lib/seo";

export const metadata: Metadata = buildPageMetadata({
  title: "Blood packages — bloodpkg",
  description:
    "Browse and filter indexed Blood packages by declared capabilities (caps), native FFI usage, official or community origin, license, and commit recency.",
  path: "/packages",
});

export const dynamic = "force-dynamic";

const CAPS = ["Clock", "Db", "Env", "Fs", "Net", "Process", "Random", "Scheduler", "Stdio", "Tty"];

export default async function PackagesPage({
  searchParams,
}: {
  searchParams: Promise<Record<string, string | string[] | undefined>>;
}) {
  const sp = await searchParams;
  const pick = (k: string) => {
    const v = sp[k];
    return typeof v === "string" ? v : "";
  };

  const query = {
    q: pick("q"),
    cap: pick("cap"),
    caps_mode: pick("caps_mode"),
    official: pick("official"),
    ffi: pick("ffi"),
    sort: pick("sort") || (pick("q") ? "relevance" : "stars"),
    cursor: pick("cursor"),
    limit: "24",
  };

  const result = await fetchPackages(query);

  const activeFilters: Array<{ label: string; value: string }> = [];
  if (query.q) activeFilters.push({ label: "query", value: query.q });
  if (query.cap) activeFilters.push({ label: "cap", value: `.${query.cap}` });
  if (query.caps_mode) activeFilters.push({ label: "mode", value: query.caps_mode.replaceAll("_", " ") });
  if (query.official) activeFilters.push({ label: "origin", value: query.official === "true" ? "official" : "community" });
  if (query.ffi) activeFilters.push({ label: "ffi", value: query.ffi === "true" ? "yes" : "no" });
  const hasFilters = activeFilters.length > 0;

  const nextHref = () => {
    const params = new URLSearchParams();
    for (const [k, v] of Object.entries(query)) {
      if (v && k !== "cursor" && k !== "limit") params.set(k, v);
    }
    if (result?.next_cursor) params.set("cursor", result.next_cursor);
    return `/packages?${params.toString()}`;
  };

  return (
    <section className="bp-band bp-band-last" style={{ paddingBlockStart: "2.25rem" }}>
      <aside className="bp-rail stack-lg">
        <div className="stack" style={{ gap: "0.45rem" }}>
          <h1 className="bp-heading">PACKAGES</h1>
          <p className="bp-rail-copy">
            browse blood packages indexed from public git repositories. filter by declared capabilities (
            <Link href="/docs#security" className="muted">caps</Link>), native ffi usage, and origin, or{" "}
            <Link href="/submit" className="muted">submit a repository</Link>.
          </p>
          <p className="bp-rail-copy">
            {result ? `${result.total.toLocaleString()} ${result.total === 1 ? "package" : "packages"} matched.` : "index unavailable."}
          </p>
        </div>

        <form action="/packages" method="GET" className="filter-form" role="search">
          <div className="field">
            <label htmlFor="f-q">search</label>
            <input
              id="f-q"
              name="q"
              type="search"
              className="input"
              defaultValue={query.q}
              placeholder="arrow, abi, owner/repo..."
              autoComplete="off"
            />
          </div>
          <div className="field">
            <label htmlFor="f-cap">requires cap</label>
            <select id="f-cap" name="cap" className="select" defaultValue={query.cap}>
              <option value="">any</option>
              {CAPS.map((c) => (
                <option key={c} value={c}>.{c}</option>
              ))}
            </select>
          </div>
          <div className="field">
            <label htmlFor="f-mode">caps mode</label>
            <select id="f-mode" name="caps_mode" className="select" defaultValue={query.caps_mode}>
              <option value="">any</option>
              <option value="empty_restricted">caps: [] (pure)</option>
              <option value="explicit_list">explicit caps list</option>
              <option value="omitted_all_local_none_fetched">omitted caps</option>
              <option value="parse_failed">parse failed</option>
            </select>
          </div>
          <div className="field">
            <label htmlFor="f-official">origin</label>
            <select id="f-official" name="official" className="select" defaultValue={query.official}>
              <option value="">all</option>
              <option value="true">official (anomalyco/blood)</option>
              <option value="false">community</option>
            </select>
          </div>
          <div className="field">
            <label htmlFor="f-ffi">native ffi</label>
            <select id="f-ffi" name="ffi" className="select" defaultValue={query.ffi}>
              <option value="">any</option>
              <option value="true">uses ffi</option>
              <option value="false">no ffi</option>
            </select>
          </div>
          <div className="field">
            <label htmlFor="f-sort">sort</label>
            <select id="f-sort" name="sort" className="select" defaultValue={query.sort}>
              <option value="relevance">relevance</option>
              <option value="stars">stars</option>
              <option value="updated">recently updated</option>
              <option value="newest">newest repos</option>
              <option value="name">name (a–z)</option>
            </select>
          </div>
          <div style={{ display: "flex", gap: "0.5rem" }}>
            <button type="submit" className="btn btn-primary" style={{ flex: 1 }}>apply</button>
            <Link href="/packages" className="btn">reset</Link>
          </div>
        </form>
      </aside>

      <div className="stack">
        {hasFilters && (
          <div className="results-bar">
            <div className="badge-row">
              {activeFilters.map((f) => (
                <span key={f.label} className="bp-stamp bp-stamp-soft" style={{ textTransform: "none" }}>
                  {f.label}: {f.value}
                </span>
              ))}
            </div>
            <Link href="/packages" className="bp-text-link small">
              clear all ×
            </Link>
          </div>
        )}

        {!result ? (
          <div className="empty-state">
            <div className="empty-title">index temporarily unavailable</div>
            <p className="empty-copy">
              the registry api could not be reached right now. please try again shortly.
            </p>
            <Link href="/docs" className="btn btn-sm">
              view documentation →
            </Link>
          </div>
        ) : result.items.length === 0 && hasFilters ? (
          <div className="empty-state">
            <div className="empty-title">no matching packages</div>
            <p className="empty-copy">
              {query.q
                ? `nothing in the index matched "${query.q}" with the active filters.`
                : "nothing in the index matched the selected filters."}
            </p>
            <div className="empty-actions">
              <Link href="/packages" className="btn btn-primary btn-sm">
                clear filters
              </Link>
              <Link href="/submit" className="btn btn-sm">
                submit a missing repo ↗
              </Link>
            </div>
          </div>
        ) : result.items.length === 0 ? (
          <div className="empty-state">
            <div className="empty-title">index is empty</div>
            <p className="empty-copy">
              no blood packages have been indexed yet. seed official packages or submit a repository url.
            </p>
            <div className="empty-actions">
              <Link href="/submit" className="btn btn-primary btn-sm">
                submit a repository ↗
              </Link>
            </div>
          </div>
        ) : (
          <>
            <div className="pkg-list">
              {result.items.map((pkg) => (
                <PackageCard key={pkg.canonical_coord} pkg={pkg} />
              ))}
            </div>
            {result.next_cursor && (
              <div style={{ paddingBlockStart: "0.5rem" }}>
                <Link href={nextHref()} className="btn">next page →</Link>
              </div>
            )}
          </>
        )}
      </div>
    </section>
  );
}
