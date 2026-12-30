# Security Policy

## Scope & Honest Limitations

`bloodpkg.com` (Phase 1) is an **index-only discovery registry**. It does not host arbitrary binaries, execute third-party Blood code, or claim perfect malware detection. Users remain responsible for auditing repositories, `caps`, and `ffi` blocks before running `blood pkg add`.

## Reporting Vulnerabilities

If you discover a security vulnerability in the `bloodpkg.com` web app, API, crawler, or manifest parser (for example: XSS in README rendering, SSRF in submission URL handling, SQL injection, or rate-limit bypass):

- Do **not** open a public issue with exploit details.
- Report it privately via GitHub Security Advisories on this repository (once published) or to the maintainer security contact published on `bloodpkg.com/docs`.

## Reporting Malicious or Compromised Packages

Use the **Report package** button on the package detail page (or `POST /v1/reports`), noting the exact Git tag / 40-character commit SHA.
