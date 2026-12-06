# Progress — v1 closure

- Spec: `02-DOCS/wiki/sdd/specs/v1-closure.md`
- Status: in progress. Secrets, Python removal, environment manager, unified
  install, Go foundation, PostgreSQL migrations/RLS and MySQL for Go Studio and
  clean templates are closed with executed evidence. Rust Studio MySQL, the real
  Docker provisioner and release installs on Windows/macOS remain open or
  partial.

## Ledger

| ID | Status | Evidence |
| --- | --- | --- |
| C1 secrets | done | `go test ./internal/compose ./internal/redact`; plans/JSON have no secret; `.env` 0600; two projects differ |
| C2 Python removal | done | `go run ./cmd/legacy-check --root .`; `git ls-files '*.py'` empty; `go test ./internal/upstream`; `node --check` both E2E runners |
| C3 Rust generators | done | `cargo clippy --locked --all-targets -- -D warnings`; generated resource migration/tests passed in a copied app |
| C4 Environment Manager | partial | `go test ./internal/envmgr` (fake HTTP/runner, checksum, traversal, selective plan); real install not executed because both toolchains exist |
| C5 Unified install | done (Go) | `lps new` completed dependencies→verify for Go clean; `.lps/install.json`; `lps setup --json` one envelope and skipped stages |
| C6 Services | partial | `go test ./internal/services`; SQLite and local MySQL 8.0.33 real; MySQL container path now waits for an authenticated `select 1` via `docker exec`; CI uses service containers via `LPS_DATABASE_URL`, so the real Docker provisioner was not executed |
| C7 Rust 0.2 | done | `cargo check/clippy/test --locked` in Studio; `cargo check --locked` generated Clean/Studio SQLite |
| C8 Go foundation | done | generated Go Studio `go test ./...`: auth flows, token API, RBAC, tenancy |
| C9 Shared frontend | done | `npm ci`, `npm run types:check`, `npm run build` in generated Studio; composition test |
| C10 Self-update | done (fake release) | `go test ./internal/selfupdate`; checksum, dry-run and atomic replace |
| C11 PostgreSQL/RLS | done (Go RLS; Rust app-level) | CI run `47597016872`: postgres go/rust admin+saas green; local PostgreSQL 18.7 completed `lps new` for Go admin and `go test ./...` used `app_test_1` (28 tables). RLS migration + `tenant.WithDBTenant` on documents/notifications and audit reads; `TestPostgresRowLevelSecurityIsolatesTenantTables` passes and fails with RLS disabled. Rust keeps application-level scope by decision |
| C12 Windows/macOS/MySQL | partial | CI runs `47597016872` (portable) and `47601555796` (MySQL matrix green for Go clean, Go Studio admin/saas/enterprise and Rust clean). Local MySQL 8.0.33 also verified. Rust Studio MySQL stays `in-progress` because its raw SQL uses PostgreSQL `ON CONFLICT`/`RETURNING`. Release installs were not run |

## Executed evidence (2026-12-06 UTC)

- CI `47597016872` — all 14 jobs green: creator, portable
  ubuntu/macos/windows, postgres go/rust admin+saas, generated go/rust
  Studio Admin and Rust clean. Rust Studio now passes `cargo fmt --check`;
  `lps verify` prints the failing command output.
- Local PostgreSQL 18.7 (mise, port 55432): `lps new` Go Studio Admin on
  PostgreSQL completed dependencies→verify; `app_test_1` held 28 tables, so
  `go test ./...` ran on PostgreSQL, not SQLite.
- Local Rust Studio Admin: `lps new` plus `lps verify` green with
  `cargo fmt --check`, `cargo clippy --all-targets -- -D warnings`,
  `cargo test --locked`, `npm run types:check` and `npm run build`.
- Playwright without Python: Go Studio Admin **7/7 passed**; Rust Studio Admin
  **9 passed, 3 skipped** (`otp`, `realtime`, `social-ui` are feature-gated).
  Desktop/tablet/mobile visual tests captured light and dark screenshots in each
  app's `test-results/`.
- Go Playwright on PostgreSQL: **7/7 passed** against `app_e2e` after
  `tools/e2e-server.mjs` learned `STARTER_E2E_DATABASE_URL` (SQLite remains the
  default).
- Go PostgreSQL RLS: migration `0006` enables `FORCE ROW LEVEL SECURITY` on
  `starter_documents` and `starter_notifications` (tenant isolation) and scopes
  `audit_events` reads while keeping inserts open. `tenant.WithDBTenant` sets
  `app.organization_id` with `SET LOCAL` inside a transaction for web requests,
  bearer API calls and the export job. Generated SaaS on PostgreSQL:
  `lps verify` green; `TestPostgresRowLevelSecurityIsolatesTenantTables` passes
  with a non-owner role and fails (`alpha documents = 3`) when RLS is disabled.
- Generated Go SaaS on SQLite: `lps new` plus `lps verify` green; the RLS test
  skips as PostgreSQL-only.
- Catalog: Go admin/saas and Rust admin/saas `postgres` are `verified` from CI
  `47597016872`; enterprise/clean `postgres` stay `unverified`. Dry-runs confirm
  admin/saas resolve without `--allow-unverified` and enterprise is refused.
- MySQL 8.0.33 local: Go clean, Go Studio Admin/SaaS/Enterprise and Rust clean
  completed `lps new` + `lps verify`. Tests used `app_go_clean_test_1`,
  `app_test_1`, `app_saas_test_1`, `app_enterprise_test_1` and
  `app_rust_clean_1` (10–28 tables each). The Go Spatie pivot index and the Rust
  documents index now have explicit names that fit MySQL's 64-character limit;
  Rust foreign keys use `foreign_id` so they match the unsigned `id` columns.
- Rust Studio Admin MySQL is `in-progress`: `access.rs`, `customers.rs` and
  `resources.rs` contain PostgreSQL-only `ON CONFLICT`/`RETURNING` SQL. The
  catalog and the matrix record the limitation; a generated app stops at
  `starter:admin` until those queries become dialect-aware.
- CI run `47601555796`: the MySQL job passed for Go clean, Go Studio
  admin/saas/enterprise and Rust clean with a `mysql:8.4` service container and
  no `--allow-unverified`.

## Next

1. Make Rust Studio MySQL dialect-aware (replace raw `ON CONFLICT`/`RETURNING`)
   or keep the combination out of v1.
2. Run the real Docker provisioner for PostgreSQL/MySQL (Docker daemon
   unavailable locally; CI uses service containers).
3. Run release installs on Windows/macOS (the portable CI job only exercises
   CLI commands).
4. Homologate additional Spatie packages with real integration tests.
