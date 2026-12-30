# Unofficial Status, Takedown & Licensing Policy

## Unofficial Project

`bloodpkg.com` is an **independent, community-maintained open-source project**. It is not affiliated with or endorsed by Anomaly (`anomalyco/blood`) unless explicitly announced.

## Takedown & Delisting Requests

Package authors, maintainers, or rights holders may request delisting or metadata removal by opening a report on the package page or submitting a maintainer inquiry with proof of repository ownership.

- **Security / malware / force-pushed tag reports:** triaged on a best-effort priority basis. Hidden packages retain an internal audit entry (`is_hidden = true`).
- **DMCA / copyright / author opt-out:** delisted from public search and API responses promptly upon verification.

## Phase 2 Redistribution Gate

Phase 1 stores metadata and `package.blood` manifest text solely for indexing and transparency. Before Phase 2 caches or redistributes package source tarballs in object storage, the crawler must detect SPDX license metadata and restrict caching to redistributable licenses with an explicit opt-out mechanism.
