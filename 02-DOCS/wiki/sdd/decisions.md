# SDD decisions (append-only)

## Universal creator (2026-12-04)

- 2026-12-04: Compose from embedded, version-pinned full trees instead of invoking `laravel new` at generation time. It makes generation deterministic, offline and independent of the user's Laravel CLI.
- 2026-12-04: Keep Laravel Rust at 0.1.4 for this release; record 0.2.0 as the next homologation.
- 2026-12-04: Ship Go Studio Admin only; Go SaaS/Enterprise are refused by the catalog rather than simulated.
- 2026-12-04: Keep the verified custom RBAC/audit/documents; Spatie adoption is a separate migration, not a dependency swap.
- 2026-12-04: No default administrator password; `STARTER_ADMIN_*` is mandatory.
- 2026-12-04: A combination is `verified` only with an executed command; PostgreSQL, MySQL, Windows/macOS and visual screenshots are recorded as unverified.
- 2026-12-04: Implement Go SaaS tenancy (organizations, memberships, invitations, tenant scoping) with negative isolation tests, and enable the SQLite row in the catalog.
- 2026-12-04: Implement Go Enterprise approvals, queued CSV exports, signed inbound webhooks with replay protection and signed outgoing webhooks with queue backoff; enable the SQLite row.
- 2026-12-04: Supersede the Rust-only v1 constitution/config with the universal creator versions. The v1 documents remain in Git history and in the Upstream Sync stream; they do not govern the current creator.

## Upstream sync and v1 consolidation (2026-12-02, from rsc/knowledge)

| Date | Slug | Decision | Why |
| --- | --- | --- | --- |
| 2026-12-02 | v1-consolidation | Decompose the brief into sub-specs; implement Upstream Sync first. | Independent subsystems; spec gate requires a checkable contract. |
| 2026-12-02 | v1-consolidation | Keep tracked upstream refs unchanged. | Laravel Rust 0.1.4 is the latest published crate; no compatible update exists. |
| 2026-12-02 | upstream-sync | Upstream tooling lives in the repository root, not `templates/base`. | Generated applications must not inherit it. |
| 2026-12-02 | upstream-sync | Compare bytes and normalized snapshots, never decode text. | Studio Admin ships binary and Unicode assets; decoding risks silent corruption. |
- 2026-12-04: Adopt Spatie Permission Go v0.1.3 for Go RBAC (roles/permissions/assignments) and add native `make-page`/`make-resource` generators; Rust Spatie adoption remains the next slice.
- 2026-12-04: Replace the Rust custom RBAC with Spatie Permission Rust v0.1.3 (teams schema, registrar, migration); verified role CRUD, assignment, permission checks and deletion.

## 2026-12-04 — bug: concurrently missing after generation (feature: dev-deps)
Repro      — Rust app generated without `lps setup`; `npm run dev`/`laravel dev` prints `concurrently: command not found`.
Cause      — `concurrently` is a devDependency, but `node_modules` was never installed; the raw npm error did not explain setup.
Fix        — `lps dev` preflight and template `predev` now name `lps setup`/`npm ci`; regression test `TestDevRequiresFrontendDependencies`.
Why missed — generated apps require setup, but direct `npm run dev` bypassed the CLI preflight.

## Native Go generators (2026-12-04)

- 2026-12-04: `starter:make-module` and `starter:make-dashboard` close the Go generator gap; both generate route, handler, page, permission, navigation and a feature test.
- 2026-12-04: A dashboard counts real rows, never fixtures. On `saas`/`enterprise` profiles each table must declare its scope (`table:column`) or acknowledge a global count (`table:global`); the command refuses otherwise, so a card cannot silently aggregate another tenant's volume.

## Open decision — PostgreSQL RLS (2026-12-06)

- Context: AC10 requires RLS on PostgreSQL. The current generated apps enforce
  tenancy in application code (`organization_id` / `scope_id` predicates).
- Options:
  1. Go only: wrap tenant requests in `db.Transaction`, run
     `SET LOCAL app.scope_id`, add policies with `FORCE ROW LEVEL SECURITY`;
     verify with a non-owner role. Rust keeps application-level isolation and is
     documented as such.
  2. Both backends: add a request-scoped transaction seam to the Rust handlers
     so `SET LOCAL` and the policies apply there too. Larger change; every
     tenant query path must join the request transaction.
  3. Defer RLS out of v1, keep application-level isolation and report AC10 as
     unverified.
- Recommendation: option 1 for v1 (smallest correct enforcement with an
  executed negative test); option 2 as the next architecture slice. Not
  implemented yet; do not claim AC10.

- 2026-12-06: AC10 is enforced in Go only for v1. PostgreSQL RLS uses `FORCE ROW LEVEL SECURITY` on `starter_documents` and `starter_notifications`, tenant-scoped `audit_events` reads with open inserts, and `SET LOCAL app.organization_id` inside a per-request transaction. Rust keeps application-level tenancy and is documented as such. Evidence: RLS test with a non-owner role passes on PostgreSQL 18.7 and fails (`alpha documents = 3`) when RLS is disabled; generated Go SaaS on PostgreSQL and SQLite pass `lps verify`.

- 2026-12-06: MySQL v1 support covers Go Studio Admin/SaaS/Enterprise, Go clean and Rust clean. Evidence: local MySQL 8.0.33 `lps new` + `lps verify` for all five; tests used real MySQL databases (`app_test_1`, `app_saas_test_1`, `app_enterprise_test_1`, `app_go_clean_test_1`, `app_rust_clean_1`). The Go Spatie pivot index and the Rust documents index get explicit names within MySQL's 64-character limit; Rust foreign keys use `foreign_id` to match unsigned `id` columns. Rust Studio MySQL stays `in-progress`: its raw SQL uses PostgreSQL `ON CONFLICT`/`RETURNING`.

- 2026-12-06: The 24 backend/profile/database combinations are verified. New evidence this round: PostgreSQL 17.12 local `lps new` + `lps verify` for Go Clean (9 tables), Rust Clean (9), Go Enterprise (27) and Rust Enterprise (34), with suites in `lps_pg_*` test slots and HTTP 200 on both enterprise apps; MySQL 8.0.33 for Rust Studio admin/saas/enterprise with suites in `app_rust_studio*_test` slots. Security scope at this point: Go RLS covered documents, notifications and audit reads; the next entry extends it to the enterprise tables.

- 2026-12-06: Go RLS now covers the enterprise tenant tables through forward-only migration `0007`: approvals, exports, webhook inbox, endpoints and deliveries get the same `tenant_isolation` policy as documents and notifications, and `DeliverWebhook` carries the organization so the job opens its own `WithDBTenant` transaction. `ReceiveWebhook` wraps its inbox insert in the token's tenant. `starter_api_tokens` stays outside RLS because bearer and webhook auth must resolve the token before the organization is known; the hash lookup is the boundary. Evidence: PostgreSQL 17.12 `lps new` + verbose `go test ./tests/feature` for Go Enterprise, including RLS isolation, cross-tenant writes and webhook delivery; SQLite enterprise generation also green.

- 2026-12-06: Tenancy activation is fail-closed. Before planning, `lps capabilities add tenancy` inspects the application database from `.env` and counts rows whose `organization_id` (Go) or `scope_id` (Rust) is still zero, excluding `audit_events`. Any count blocks the plan and lists the tables; the operator assigns ownership with a reviewed forward data migration and moves Rust files from `scopes/0`, then reruns. The command never chooses an organization or rewrites data. The procedure lives in `docs/upgrades/tenancy-activation.md`. Evidence: SQLite, PostgreSQL 17.12 and MySQL 8.0.33 refusals with real counts; the plan succeeds after assignment.

- 2026-12-06: Rust RLS is implemented for PostgreSQL. A `tenant_scope` middleware opens one transaction per authenticated web request and sets `app.scope_id` with `set_config(..., true)`; bearer API calls and the inbound webhook transaction set it explicitly. Migration `0008` scans every table with a `scope_id` column and applies `FORCE ROW LEVEL SECURITY` (audit reads scoped, inserts open), generated resource migrations call `tenancy::protect_postgres`, and `starter_api_tokens` stays outside because auth resolves it before the tenant. Evidence: `tests/rls.rs` passes with a non-owner role on PostgreSQL 17.12, the generated Rust Enterprise app passes `lps verify`, the generated `admin_invoices` table carries the policy, and SQLite/MySQL suites stay green. The earlier app-level-only decision is superseded.

- 2026-12-06: Rust Studio MySQL is unblocked and `verified`. The starter uses the framework's portable query builder (`insert_get_id`, `insert_or_ignore`, `update`, `delete`, `exists`) and driver-branched `SELECT ... FOR UPDATE` (SQLite omits the clause) instead of raw `ON CONFLICT`/`RETURNING` SQL. The test harness infers the MySQL driver from a `mysql://` or `mariadb://` `STARTER_TEST_DATABASE_URL`. Evidence: MySQL 8.0.33 `lps new` + `lps verify` for admin (30 tables), saas (34) and enterprise (34); suites ran in `app_rust_studio*_test_1` slots (31-35 tables); HTTP `/up`, `/login` and `/api/version` returned 200; template `cargo clippy --all-targets -D warnings` green.

- 2026-12-06: Self-update authentication uses an Ed25519 detached signature over `checksums.txt` (`checksums.txt.sig`), verified with public keys embedded at build time (`version.ReleasePublicKeys`). The checked release is pinned (asset, checksums and signature URLs); `Apply` never re-fetches `latest`; semver ordering prevents downgrades; missing signatures, empty anchors, unknown keys, bad hashes and invalid versions are refused with no unsigned fallback. Rotation ships a transition release embedding both keys; a compromised key requires a manually verified binary with the new anchor. GoReleaser signs and self-verifies via `lps-sign --expect-public`; the release workflow verifies the manifest and attests provenance. Evidence: local signed bundle applied; tampered/unsigned/no-anchor bundles refused; selfupdate/releasesign tests green. No public release was published.

- 2026-12-06: The install journal hashes per-stage inputs (lockfiles, migration files, source trees, logical database without credentials, admin identity) and invalidates dependent stages when an upstream stage reruns. It checks `node_modules` and `public/build`, writes atomically with fsync, surfaces save errors, and holds a per-project lock that steals stale locks after six hours. `lps dev` now fails on readiness timeout, kills its process group and waits a bounded 10s instead of warning and hanging. Evidence: install tests for frontend/lockfile invalidation, missing output, save failure, concurrent/stale lock and command timeout; a dev timeout test confirms the child PID is gone.

- 2026-12-06: Spatie Health is adopted in both backends. Go `laravel-health-go v0.1.2` registers Database, Cache and UsedDiskSpace checks with a token-protected `/health`; Rust `spatie-laravel-health v0.1.5` registers Database and UsedDiskSpace with an in-memory store and mounts `/health` plus `/health/results`. The token is generated per Studio project (`HEALTH_SECRET_TOKEN`) and documented as `APP_HEALTH_TOKEN` in `.env.example`. Activitylog, Media Library and Query Builder ports compile against go.laravel.com 0.2.0 but are not selected because the native audit, documents and query layers already carry tenant, RLS, quota and contract behavior; replacing them would duplicate systems. Evidence: Go and Rust health tests, Go port compile checks, `docs/research/spatie-package-audit.md`.
