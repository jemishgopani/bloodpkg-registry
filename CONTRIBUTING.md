# Contributing to bloodpkg.com

Thank you for contributing! `bloodpkg.com` is an open-source, unofficial community package registry for the Blood programming language.

## Development Workflow

1. Run `make test` before opening a pull request.
2. Any change to `services/api/internal/parser` should include a fixture in `services/api/testdata/` and a golden test case.
3. Database schema changes belong in a new numbered SQL file under `services/api/internal/db/migrations/` (never edit an already-released migration).
4. API changes must update `docs/openapi.yaml`.
5. Keep Phase 1 lean: do not introduce Redis or mandatory cloud services without an ADR under `docs/adr/`.

## Reporting New Manifest Syntax

Because Blood is pre-alpha, `package.blood` syntax may evolve. Please open an issue with a minimal sample manifest (or link to a public commit) so we can add a fixture and bump the parser version cleanly.

## Licensing

By submitting a contribution, you agree to license it under the MIT License.
