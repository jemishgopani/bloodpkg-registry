# bloodpkg

Unofficial community package index for the [Blood](https://github.com/anomalyco/blood) programming language.

**[bloodpkg.com](https://bloodpkg.com)**

[![License: MIT](https://img.shields.io/badge/license-MIT-ff4258.svg)](LICENSE)
[![Status: Experimental](https://img.shields.io/badge/status-experimental%20%2F%20phase%201-ff4258.svg)](https://bloodpkg.com/docs)

> **Experimental:** Blood is pre-alpha and subject to breaking changes. Packages listed on bloodpkg.com are automatically indexed from public Git repositories. Always inspect source code, declared `caps`, and native `ffi` blocks before use.

---

## Overview

Blood does not currently ship a central third-party package registry. Packages are installed from Git repositories via `blood pkg add`.

**bloodpkg** is a minimal, transparent discovery index focused on manifest-level metadata and provenance, so developers can evaluate packages before installing them.

This is an independent community project and is not affiliated with or endorsed by Anomaly (`anomalyco/blood`).

---

## Key Features

- **Canonical Git coordinates** — Indexes packages by `github:owner/repo` or `github:owner/repo//subpath` to avoid name collisions and support monorepos.
- **`package.blood` parsing** — Extracts manifest metadata, runtime `caps`, `test_caps`, dependencies, grants, and doc warnings while retaining the raw manifest.
- **Tri-state capability reporting** — Distinguishes `caps: []` (no direct host capabilities) from omitted `caps` (allows all locally, none when fetched).
- **Native FFI visibility** — Flags packages that declare native C, Obj-C, or Win32 sources.
- **Commit SHA provenance** — Resolves Git tags to 40-character commit SHAs and provides copyable SHA-pinned install commands.
- **Search and filtering** — Filter by query, capability, official vs. community origin, FFI usage, and recency.
- **Community submissions** — Submit public GitHub repositories via the web UI or API.
- **Machine-readable API** — Versioned `/v1` JSON endpoints, `/v1/index.json`, and `/llms.txt`.

---

## Current Status

| | |
| --- | --- |
| **Phase** | 1 — Index only |
| **Package hosting** | Not included |
| **Code execution** | Never |
| **Installation** | Still via `blood pkg add` (Git) |
| **Blood version** | Pre-alpha (breaking changes expected) |

bloodpkg does **not** host package tarballs or replace Git-based installation. Trust signals are provided for transparency, not as a security audit.

---

## How It Works

1. Seeds first-party packages from `anomalyco/blood/pkg/*`, curated lists, and user submissions.
2. Resolves the latest Git tag (or default branch `HEAD`) to an exact commit SHA.
3. Parses `package.blood` manifests without executing code.
4. Stores metadata and exposes it through the API and web UI.

---

## Links

| | |
| --- | --- |
| **Website** | [bloodpkg.com](https://bloodpkg.com) |
| **Package Index** | [bloodpkg.com/packages](https://bloodpkg.com/packages) |
| **Docs & API** | [bloodpkg.com/docs](https://bloodpkg.com/docs) |
| **Submit a package** | [bloodpkg.com/submit](https://bloodpkg.com/submit) |
| **Agent index** | [bloodpkg.com/llms.txt](https://bloodpkg.com/llms.txt) |
| **Catalog snapshot** | [bloodpkg.com/v1/index.json](https://bloodpkg.com/v1/index.json) |
| **Blood language** | [github.com/anomalyco/blood](https://github.com/anomalyco/blood) |

---

## Submitting a Package

Submit any public GitHub repository that contains a `package.blood` file:

**[bloodpkg.com/submit](https://bloodpkg.com/submit)**

Accepted formats:

```text
https://github.com/owner/repo
github:owner/repo
github:owner/repo//subpath
```

Submissions are queued for indexing. You can optionally provide an email address for confirmation (never shown publicly).

---

## Development

```text
services/api/   Go API, background worker, and package.blood parser
apps/web/       Next.js frontend
docs/           API spec and policies
```

```bash
cp .env.example .env
docker compose up -d db

# Backend
cd services/api
go run ./cmd/bloodpkg migrate
go run ./cmd/bloodpkg seed --blood-limit 15
go run ./cmd/bloodpkg serve

# Frontend
cd apps/web
pnpm install
pnpm dev
```

```bash
make test
```

## Automatic Package Re-Sync

The Go API server runs an embedded auto-sync scheduler alongside the job worker (when `WORKER_ENABLED=true` and `SYNC_ENABLED=true`). Sync only reads public Git metadata and `package.blood` manifests — it never hosts packages, executes code, or overwrites admin `is_hidden` visibility.

- Unchanged commit SHAs skip manifest/README fetching and only update `last_checked_at`.
- Changed SHAs re-parse `package.blood`, update `caps`, native `ffi`, dependencies, ref/tag, and commit SHA, and record tag mutations.
- Missing repositories/manifests are marked `last_sync_status='missing'` (`is_unavailable=true`) without deleting historical versions.
- Rate limits pause the batch cleanly with backoff; one failing repository never aborts the batch.

Manual sync command:

```bash
cd services/api
go run ./cmd/bloodpkg sync --limit 20
go run ./cmd/bloodpkg sync --coordinate github:anomalyco/blood//pkg/abi --force
```

Sync environment variables:

| Variable | Default | Purpose |
| --- | --- | --- |
| `SYNC_ENABLED` | `true` | Enable scheduled background re-sync inside `serve` |
| `SYNC_INTERVAL` | `6h` | Minimum interval before re-checking a package |
| `SYNC_BATCH_SIZE` | `10` | Packages checked per scheduled batch (`1–100`) |
| `SYNC_POLL_EVERY` | `10m` | How often the worker wakes to check due packages |

---

## Contributing

Issues and pull requests are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md), [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md), and [SECURITY.md](SECURITY.md).

- Parser changes should include a real manifest fixture in `services/api/testdata/`.
- Schema changes belong in a new numbered SQL migration.
- API changes should be reflected in `docs/openapi.yaml`.

---

## License

[MIT](LICENSE)
