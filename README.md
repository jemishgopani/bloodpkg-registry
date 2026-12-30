# bloodpkg

Unofficial community package index for the [Blood](https://github.com/anomalyco/blood) programming language.

**[bloodpkg.com](https://bloodpkg.com)**

[![License: MIT](https://img.shields.io/badge/license-MIT-ff4258.svg)](LICENSE)
[![Status: Experimental](https://img.shields.io/badge/status-experimental%20%2F%20phase%201-ff4258.svg)](https://bloodpkg.com/docs)

> **Experimental:** Blood is pre-alpha and subject to breaking changes. Packages listed on bloodpkg.com are automatically indexed from public Git repositories. Always inspect source code, declared `caps`, and native `ffi` blocks before use.

## Overview

Blood does not currently ship a central third-party package registry; packages are installed from Git repositories via `blood pkg add`. **bloodpkg** provides a minimal, transparent discovery index focused on manifest-level metadata and provenance so developers can evaluate packages before installing them.

This is an independent community project and is not affiliated with or endorsed by Anomaly (`anomalyco/blood`).

## Key Features

- **Canonical Git coordinates:** Indexes packages by `github:owner/repo` (or `github:owner/repo//subpath`) to avoid name collisions across repositories and support monorepos.
- **`package.blood` parsing:** Extracts manifest metadata, runtime `caps`, `test_caps`, dependencies, grants, and `///` doc warnings while retaining the raw manifest.
- **Tri-state capability reporting:** Distinguishes `caps: []` (no direct Blood host capabilities) from omitted `caps` (allows all locally, none when fetched).
- **Native FFI visibility:** Flags `ffi: .Some { ... }` blocks (including packages declaring `caps: []` alongside native C/Obj-C/Win32 sources).
- **Commit SHA provenance:** Resolves Git tags to 40-character commit SHAs, logs moved tags, and provides copyable SHA-pinned `blood pkg add` commands.
- **Search and filtering:** Filter by query, capability, `caps` mode, official vs. community origin, FFI usage, and recency.
- **Community submissions:** Submit public GitHub repositories via the web UI or API, with optional email confirmation.
- **Machine-readable API:** Versioned `/v1` JSON endpoints, `/v1/index.json`, and `/llms.txt`.

## Current Status

- **Phase 1 — Index only:** bloodpkg does **not** host package tarballs, execute third-party code, or replace Git-based installation.
- **Blood is pre-alpha:** Manifest syntax and `blood pkg` behavior may change without notice. Raw manifests are preserved so entries can be reparsed as the format evolves.
- **Security limitation:** No automated index can guarantee package safety. Trust signals are provided for transparency, not as a security audit.

## How It Works

1. Seeds first-party packages from `anomalyco/blood/pkg/*`, curated community lists, and user-submitted GitHub repositories.
2. Resolves the latest Git tag (or default branch `HEAD`) to an exact 40-character commit SHA.
3. Discovers and parses `package.blood` manifests without executing code, flagging omitted `caps`, native `ffi` blocks, doc warnings, and tag mutations.
4. Stores metadata in PostgreSQL and exposes a read API and web UI at [bloodpkg.com](https://bloodpkg.com).

## Links

- **Website:** [https://bloodpkg.com](https://bloodpkg.com)
- **Package Index:** [https://bloodpkg.com/packages](https://bloodpkg.com/packages)
- **Documentation & API:** [https://bloodpkg.com/docs](https://bloodpkg.com/docs)
- **Agent Index:** [https://bloodpkg.com/llms.txt](https://bloodpkg.com/llms.txt)
- **Catalog Snapshot:** [https://bloodpkg.com/v1/index.json](https://bloodpkg.com/v1/index.json)
- **Blood Language:** [https://github.com/anomalyco/blood](https://github.com/anomalyco/blood)

## Submitting a Package

Submit any public GitHub repository containing a `package.blood` file at **[bloodpkg.com/submit](https://bloodpkg.com/submit)**.

Accepted formats:

- `https://github.com/owner/repo`
- `github:owner/repo`
- `github:owner/repo//subpath` (for monorepos)

Submissions are queued for indexing and rate-limited. Optionally provide an email address to receive a confirmation message (never exposed publicly).

## Development & Local Setup

```text
services/api/   Go API, background worker, and package.blood parser
apps/web/       Next.js (App Router) frontend deployed on Cloudflare Workers
docs/           ADR, OpenAPI 3.1 spec, and takedown policy
```

```bash
cp .env.example .env
docker compose up -d db

# Backend (Go + PostgreSQL)
cd services/api
go run ./cmd/bloodpkg migrate
go run ./cmd/bloodpkg seed --blood-limit 15
go run ./cmd/bloodpkg serve

# Frontend (Next.js)
cd apps/web
pnpm install
pnpm dev
```

Run checks:

```bash
make test
```

## Contributing

Issues and pull requests are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md), [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md), and [SECURITY.md](SECURITY.md) before submitting changes.

- Parser updates should include a real manifest fixture in `services/api/testdata/`.
- Schema changes belong in a new numbered SQL migration under `services/api/internal/db/migrations/`.
- Keep API changes reflected in `docs/openapi.yaml`.

## License

Licensed under the [MIT License](LICENSE).
