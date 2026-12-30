# bloodpkg.com — Blood Package Registry (Phase 1 MVP)

An open-source, unofficial community discovery registry and manifest/capability inspector for the [Blood](https://github.com/anomalyco/blood) programming language.

> **Experimental Status:** Blood is pre-alpha and subject to breaking changes. Packages indexed here are **automatically crawled from public Git repositories**. Always review source code, capabilities (`caps`), and native `ffi` blocks before use.

## What Makes `bloodpkg.com` Different

Rather than duplicating general project lists (`blood.so`, `hol.org` / `awesome-blood`), `bloodpkg.com` focuses on **registry-native trust and manifest intelligence**:

- **Canonical Git coordinate identity** (`github:owner/repo` and `github:owner/repo//subpath`) so colliding `package.blood` names never overwrite each other.
- **Tri-state `caps` semantics** grounded in upstream `anomalyco/blood` rules (`explicit_list`, `empty_restricted`, `omitted_all_local_none_fetched`, `parse_failed`) — separating runtime `caps` from `test_caps`.
- **Native `ffi` inspection** — highlights packages that declare `caps: []` yet compile C/Objective-C sources or link system frameworks/libraries (e.g., `pkg/ui`).
- **Tag-mutation detection & SHA pinning** — resolves Git tags to 40-character commit SHAs, logs force-pushed/moved tags, and offers SHA-pinned `blood pkg add` commands.
- **Capability & dependency diffs** — compare two versions side-by-side to catch permission escalations.
- **Agent- & CLI-ready API** — versioned `/v1` REST API (OpenAPI 3.1), `/v1/index.json`, and `/llms.txt`.

## Repository Layout

```text
package-manager/
├── services/api/          # Single Go binary: HTTP API + Postgres job worker + package.blood parser
│   ├── cmd/bloodpkg/      # Subcommands: serve, migrate, seed, crawl, reparse, parse-file
│   ├── internal/          # config, parser, source (GitHub), trust, db, jobs, httpapi
│   └── testdata/          # Real package.blood / workspace.blood fixtures from anomalyco/blood
├── apps/web/              # Next.js (App Router + TypeScript) frontend for bloodpkg.com
├── docs/                  # ADR-001, OpenAPI 3.1 spec, TAKEDOWN.md
├── .github/workflows/     # CI workflow
└── docker-compose.yml     # Local PostgreSQL 16 + API + Web stack
```

## Quick Start

### 1. Start PostgreSQL (recommended for local dev)

```bash
cp .env.example .env
docker compose up -d db
```

### 2. Migrate, seed, and run the Go API

```bash
cd services/api
export DATABASE_URL="postgres://bloodpkg:bloodpkg_dev_password@localhost:5432/bloodpkg?sslmode=disable"
go run ./cmd/bloodpkg migrate
# Optional: set GITHUB_TOKEN for 5,000 req/hr instead of 60 req/hr
go run ./cmd/bloodpkg seed --blood-limit 15
go run ./cmd/bloodpkg serve
```

You can also inspect any local `package.blood` file without Postgres:

```bash
cd services/api
go run ./cmd/bloodpkg parse-file testdata/ui_package.blood
```

### 3. Run the Next.js web frontend

```bash
cd apps/web
pnpm install
BLOODPKG_API_URL=http://localhost:8080 NEXT_PUBLIC_API_URL=http://localhost:8080 pnpm dev
```

Visit `http://localhost:3000`.

### Full Docker Stack

```bash
docker compose up --build
```

## Verification

```bash
make test
```

## License

Licensed under the MIT License ([LICENSE](LICENSE)).
