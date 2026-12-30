# ADR-001: Phase 1 Lean Architecture & Manifest Identity

- **Status:** Accepted
- **Date:** 2026-12-30

## Context

The initial `Blood_Package_Registry_Plan.pdf` proposed Go + Next.js + PostgreSQL + Redis + separate workers + Fly.io + Vercel + Cloudflare for an index-only MVP, keyed around `packages.name`. Verification against `anomalyco/blood` (`docs/guide/packages.md` and real `pkg/*/package.blood` files) revealed four critical constraints:

1. Multiple Git repositories can declare the same `name` in `package.blood`, and first-party packages live in monorepo subdirectories (`anomalyco/blood/pkg/*`).
2. `caps` omitted means **all host capabilities locally** and **none when fetched**, distinct from `caps: []` (explicitly none).
3. Packages can declare `caps: []` while compiling native C/Objective-C/Win32 code via `ffi: .Some { value: Ffi { ... } }` (e.g., `pkg/ui`).
4. `blood pkg` supports pinning to exact Git commit SHAs and tags; tags are mutable and can be force-pushed.

## Decisions

1. **Canonical identity = Git coordinate** (`github:owner/repo` or `github:owner/repo//subpath`). `manifest_name` is searchable and non-unique.
2. **Single Go binary + PostgreSQL 16 (no Redis in Phase 1).** Background crawling uses a Postgres-backed job queue (`crawl_jobs` with `FOR UPDATE SKIP LOCKED`), and search uses weighted `tsvector` + `pg_trgm`.
3. **Preserve `raw_manifest` verbatim** per version so parser upgrades can run offline via `bloodpkg reparse`.
4. **Tri-state `caps_mode` + separate `test_caps` + parsed `ffi` metadata.**
5. **Immutable provenance tracking:** Resolve every Git tag to its 40-char commit SHA and record changes in `tag_mutations`.
6. **Multi-source discovery:** Prioritize curated seeds (`anomalyco/blood/pkg/*`, `awesome-blood`), manual submissions, and Git Trees API over GitHub Code Search alone.

## Consequences

- Fewer moving parts, lower MVP hosting cost (~\$0–\$15/mo), and lower maintainer burden.
- Clean `SourceProvider`, `ManifestParser`, and `store.Store` interfaces let Phase 2 add Cloudflare R2 caching, GitLab/Codeberg adapters, and GitHub OAuth ownership claiming without rewriting core logic.
