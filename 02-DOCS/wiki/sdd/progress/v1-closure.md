# Progress — v1 closure

## Stabilization pass — 2026-12-07 (current candidate)

- Initial HEAD: `047e9f3`. General verification run `47936765551` failed 8/22
  jobs on Rust Studio `clippy::needless_question_mark`; acceptance run
  `47934327059` was on `ebb0ac6` and never compiled Rust Studio.
- Status: **v1.0 accepted for the primary Arch platform** (owner decision,
  2026-12-07; no release/tag). Final
  candidate `1a9c2a1`: verification `47962372977` **29/29** and acceptance
  `47962381921` **26/26** green, including 24/24 data combinations, real
  `postgres-security`, S3Mock, Studio Go/Rust and the six dev-loop jobs. On
  Arch, G15 physical ENOSPC at extraction and journal, a real proxy network
  cut, and the managed-service crash/reconcile (Docker CLI + rootless Podman)
  are executed; G17 candidate `0.1.0` updated to `0.2.0` from a signed test
  bundle and all negatives were refused. G16 Windows browser and G04 clean
  Windows/macOS hosts are deferred by the owner; Rust outgoing webhooks are
  `partial` and owner-pending; the crash injection on a real Docker daemon
  remains a test-environment limit.
- Clippy: generated Rust Studio on the pinned 1.99.0 toolchain passed fmt,
  clippy `-D warnings`, 14 tests, types, build and `lps verify`.
- PostgreSQL: shared role rules now reject CREATEDB, database/schema ownership
  and schema/database CREATE in both probes; table checks require FORCE RLS,
  expected policies, no extra/PUBLIC grants and the expected tenant set; real
  negative tests create a disposable database and cover cross-tenant DML,
  connection reuse, SET ROLE, DISABLE RLS and ownership transfer. Unit tests
  pass; real PostgreSQL execution is in `postgres-security`.
- S3: the contract now carries `complete`, `generated_at`, `objects`, `unowned`
  and `missing`; both discrepancies block activation; empty, stale, malformed,
  overlapping, wrong-disk or out-of-scope files are rejected; PostgreSQL/MySQL
  recount from the migrator connection so RLS cannot hide rows. Unit tests
  pass; S3Mock candidate run pending.
- Dev runner: `SERVER_PORT`/`SERVER_HOST` now pin the listener to the readiness
  URL. Linux Go and Rust real cycles passed with a busy port, `/up`, `/login`,
  SIGINT exit 0, free port and one instrumented browser call. Windows/macOS
  jobs are in the six-job acceptance matrix.
- Evidence detail: `docs/verification/final-report-2026-12-07.md` and
  `02-DOCS/wiki/ftd/omp-estabilizacion-v1.md`.

The ledger below is the historical corrective record; do not read its `done`
entries as current-candidate CI evidence.

- Spec: `02-DOCS/wiki/sdd/specs/v1-closure.md`
- Status: v1 gates closed except the physical journal failure matrix (G15) and
  the G16 browser-visual/full per-OS failure matrix. The clean installer, real
  Docker provisioner (PostgreSQL and MySQL), all 24 data combinations, release
  installs on Windows/macOS, the three-OS dev loop, the S3 application-driver
  inventory and the visual comparison have executed evidence. No public release
  or v1.0 tag has been published.

## Ledger

| ID | Status | Evidence |
| --- | --- | --- |
| C1 secrets | done | `go test ./internal/compose ./internal/redact`; plans/JSON have no secret; `.env` 0600; two projects differ |
| C2 Python removal | done | `go run ./cmd/legacy-check --root .`; `git ls-files '*.py'` empty; `go test ./internal/upstream`; `node --check` both E2E runners |
| C3 Rust generators | done | `cargo clippy --locked --all-targets -- -D warnings`; generated resource migration/tests passed in a copied app |
| C4 Environment Manager | done | `go test ./internal/envmgr`; CI `47620108115` clean `ubuntu:24.04`: installed Go 1.27.4, Rust 1.99.0 and Node 24.11.0; an empty HOME/PATH run installed Go/Node and the second invocation found them |
| C5 Unified install | done | `lps new` completed dependencies→verify for Go and Rust Clean in clean containers; `.lps/install.json`; `lps setup --json` one envelope and skipped stages; toolchain preflight runs inside `lps new`/`setup` |
| C6 Services | done | `go test ./internal/services`; SQLite, local PostgreSQL 17.12 and MySQL 8.0.33 real; CI `47934327059` `docker-provisioner` provisioned managed PostgreSQL and managed MySQL for Go and Rust: restricted runtime role, MySQL protected defaults file, migrator test-copy grants, two same-name projects and restart reconciliation. External PostgreSQL 18.7 ran without Docker |
| C7 Rust 0.2 | done | `cargo check/clippy/test --locked` in Studio; `cargo check --locked` generated Clean/Studio SQLite |
| C8 Go foundation | done | generated Go Studio `go test ./...`: auth flows, token API, RBAC, tenancy |
| C9 Shared frontend | done | `npm ci`, `npm run types:check`, `npm run build` in generated Studio; composition test |
| C10 Self-update | done (fake release) | `go test ./internal/selfupdate`; checksum, dry-run and atomic replace |
| C11 PostgreSQL/RLS | done (Go and Rust RLS) | CI run `47597016872`: postgres go/rust admin+saas green; local PostgreSQL completed `lps new` for Go admin. Go migration `0006` applies `FORCE ROW LEVEL SECURITY` to documents, notifications and audit reads; forward-only `0007` extends it to approvals, exports and the webhook inbox/endpoints/deliveries. Rust migration `0008` protects every table with a `scope_id` column, the `tenant_scope` middleware opens a request transaction with `app.scope_id`, and bearer/webhook paths set the same scope. Generated resource migrations call `protect_postgres`. `starter_api_tokens` stays application-scoped in both because auth resolves it before the tenant. Tests prove counts and cross-tenant writes with a non-owner role; the Go test fails with RLS disabled |
| C12 Windows/macOS platforms | done | CI `47620108115`: the cross-built release binary created and verified Go and Rust Clean apps on `windows-latest` and `macos-latest`; `windows-latest` also exposed and fixed the SQLite test URL, `macos-latest` passed both backends |
| C13 Rust Studio MySQL | done | MySQL 8.0.33 local: `lps new` + `lps verify` for admin (30 tables), saas (34) and enterprise (34); suites ran in `app_rust_studio*_test_1` slots (31-35 tables); HTTP `/up`, `/login`, `/api/version` returned 200; `cargo clippy --all-targets -D warnings` green |
| C14 PostgreSQL remaining combos | done | PostgreSQL 17.12 local: `lps new` + `lps verify` for Go Clean (9 tables), Rust Clean (9), Go Enterprise (27) and Rust Enterprise (34); tests ran in `lps_pg_*` test slots; HTTP 200 on `/up`, `/login`, `/api/version` for both enterprise apps. All 24 backend/profile/database combinations are verified |
| C15 Tenancy activation preflight | done | `lps capabilities add tenancy` counts rows with `organization_id` (Go) or `scope_id` (Rust) at 0 across SQLite, PostgreSQL and MySQL; it refuses with the table counts and only plans after assignment. Evidence: SQLite 2 rows, PostgreSQL 17.12 3 rows, MySQL 8.0.33 4 rows refused; re-run passed after the update; `go test ./internal/upgrade ./internal/cli`. CI `47934327059` `s3-provisioner`: the Go and Rust apps inventory their configured S3 disk with `starter:storage:inventory`, fail closed when unreachable, report two unowned objects and accept a reviewed empty inventory |
| C17 Journal and dev runner | done | Stage fingerprints hash manifest, lockfiles, migrations, source trees and the logical database; upstream invalidation and output checks. Journal is atomic with surfaced errors and a per-project lock. `lps dev` fails on timeout, stops the process group and bounds cleanup. Tests cover invalidation, missing output, save failure, concurrent/stale lock, command timeout and a real dev timeout with PID cleanup |
| C18 Spatie Health | done | Health Go 0.1.2 and Rust 0.1.5 adopted in Studio with Database/Cache/Disk checks, per-project `HEALTH_SECRET_TOKEN`, and token-protected `/health` (`/health/results` on Rust). Go test covers 403/200/503; Rust test covers 403/200. Permission remains adopted; Activitylog/Media/Query Builder compile on Go but stay unselected to avoid duplicating native tenancy/audit/documents/query contracts |
| C16 Signed self-update | done (local signed bundle); no public release | Ed25519 signature over `checksums.txt` with embedded trust anchors, pinned release URLs, semver downgrade guard and no unsigned fallback. Tests cover valid, tampered, wrong signer, missing signature, empty anchor, bad hash, downgrade, dry-run and write failure; a local signed bundle updated a test binary and negative bundles were refused. GoReleaser signs via `lps-sign`; the release workflow verifies and attests provenance |
| C19 Visual fidelity | done | Generated from `14b5488` on SQLite: Go Studio Admin Playwright 7/7; Rust Studio Admin 9 passed, 3 feature-gated skipped; desktop/tablet/mobile light+dark screenshots reviewed (no overflow, theme/keyboard work); `docs/verification/evidence/g12` |
| C20 PostgreSQL roles/RLS | done (external and managed) | 2026-12-07: PostgreSQL 18.7 real; Go and Rust SaaS `lps setup` complete with `LPS_DATABASE_URL`/`LPS_MIGRATION_DATABASE_URL`, no Docker daemon. `secure` verified 8 (Go) and 6 (Rust) protected tables; runtime roles `rolsuper=f`, `rolbypassrls=f`, `rolcreatedb=f`; direct SQL rejected cross-tenant writes, `SET ROLE`, `DISABLE RLS` and ownership transfer; `lps verify` repeats the gate and rejects a temporary superuser. CI `47934327059` also ran the managed PostgreSQL container for Go and Rust (restricted runtime, same-name projects, reconciliation). MySQL managed roles are covered by C6 |
| C21 Service source/journal | done (unit) + external system | `Resolve` before toolchains; explicit DSN never falls back; project-hash container names, legacy refusal, intent-before-run, atomic journal, reconciliation; `go test ./internal/services ./internal/install`; external Go/Rust installs |
| C22 Locks/context/dev | done (three OS) | `flock`/`LockFileEx`, corrupt journal, cancellation tests; real `lps dev` on Go SaaS: `/up`, `/login`, `/api/version` 200, SIGINT exit 0, no listeners/orphans; browser-once-after-ready test. CI `47934327059` dev-loop passed on Ubuntu, Windows and macOS; Windows tolerates a `taskkill` race after readiness. Browser visual opening and the full per-OS failure matrix remain not run |
| C25 G15 fault injection | done (fault injection); physical ENOSPC NOT RUN | `oslock` shared by install and toolchains; abrupt-kill lock release, live-owner refusal, truncated download, extraction write failure keeps the previous install, concurrent Go installs serialize, cancelled install leaves no completed stage, journal corruption/write failure. `go test ./...` and cross-builds green. Physical disk-full/real network cut remain NOT RUN |
| C24 Acceptance harnesses | Docker/MySQL/S3/dev-loop executed | CI `47934327059` on `ebb0ac6`: **17/17 green** — managed PostgreSQL/MySQL, S3 app-driver Go/Rust, clean-install Go/Rust, platform installs, dev-loop. Prior CI `47898058107`: dev-loop Ubuntu/Windows/macOS PASS, clean-install Go/Rust PASS, platform-install Windows/macOS PASS; Run `47919824713` on `f376503`: **15/15 green** (and `47914016736` on `8756cc1` before the G15 lock changes). — Docker Go/Rust, S3, clean-install Go/Rust, platform install Windows/macOS, dev-loop Ubuntu/Windows/macOS. The run exposed and fixed a double-quoted application password. Managed MySQL and the app-driver S3 inventory passed in `47934327059`; no v1.0. `scripts/acceptance-docker.sh` (Go/Rust managed container, role check, same-name projects, restart reconciliation), `scripts/dev-loop-check.mjs` (Ubuntu/Windows/macOS; Linux passed), `scripts/s3-inventory.sh` + `--storage-inventory` (no inventory fail-closed; 2 unowned conflict; empty plan) and the `acceptance.yml` jobs `docker-provisioner`, `dev-loop`, `s3-provisioner`. `lps setup --skip-admin` and Windows process-tree termination added. No v1.0 publication |
| C23 Toolchains/S3 | done (S3 app driver and clean install) | Staged extraction with rollback, atomic Rustup install, existing Rustup/CARGO_HOME reuse, project-dir inspection, pinned clean Rust toolchain; S3 app-driver inventory and unknown-disk fail-closed, unreadable local storage error; clean-install Go/Rust passed in `47934327059`. An incompatible pre-existing toolchain reinstall was not repeated |

## Corrective evidence (2026-12-07)

- HEAD `0d8fb0b`, clean tree at start. `go test ./...` and `go vet ./...`
  green after the changes.
- External PostgreSQL 18.7 on port 55432. Go SaaS:
  `lps setup` services→migrate→secure (8 tables)→admin→frontend→backend→verify;
  `lps verify` repeated the runtime gate. Direct SQL with the application DSN:
  unfiltered count 0, cross insert rejected, `SET ROLE` and `DISABLE RLS`
  rejected. Rust SaaS: same flow, 6 protected tables, `tests/rls.rs` passes
  with the migrator connection under FORCE RLS.
- Negative gate: temporary `ALTER ROLE … SUPERUSER`; `lps verify --fast` failed
  with `the runtime role is a superuser and bypasses every RLS policy`; role
  restored.
- Linux dev cycle: real `lps dev`, readiness, `/up` 200, `/login` 200,
  `/api/version` 200; SIGINT exit 0; no listeners on 8000/5173 and no leftover
  npm/vite processes.
- Failure-path tests: live lock not stolen, corrupt install/service journal
  explicit, intent journal before `docker run`, journal write failure aborts,
  toolchain extraction failure keeps the previous install, Rustup reuse keeps
  the global default, S3 activation refused.
- Executed in CI `47934327059`: real managed PostgreSQL/MySQL, the three-OS dev
  loop, the S3 application-driver inventory and the clean-install jobs. Still
  NOT RUN: physical disk-full/network interruption, the G16 browser-visual and
  per-OS failure matrix, and an incompatible pre-existing toolchain reinstall.
  The local host has no Docker daemon; the container evidence is the CI run.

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
- Rust Studio MySQL was previously blocked by PostgreSQL-only
  `ON CONFLICT`/`RETURNING` SQL in `access.rs`, `customers.rs` and
  `resources.rs`; the rewrite below removed that blocker.
- CI run `47601555796`: the MySQL job passed for Go clean, Go Studio
  admin/saas/enterprise and Rust clean with a `mysql:8.4` service container and
  no `--allow-unverified`.

- Rust Studio MySQL (local 8.0.33 on 127.0.0.1:3307, 2026-12-06):
  `lps new` completed dependencies→verify for **admin**, **saas** and
  **enterprise**; the databases held 30/34/34 tables and the bootstrap created
  one admin, one platform role and the Spatie grants. `lps verify` (with
  `STARTER_TEST_DATABASE_URL=mysql://…/app_rust_studio*_test`) ran
  `cargo fmt --check`, `cargo clippy --all-targets -- -D warnings`,
  `cargo test --locked`, `npm run types:check` and `npm run build` green; the
  framework leased `app_rust_studio*_test_1` slots (31-35 tables).
  Template suites on MySQL: 14 tests passed. HTTP smoke on the generated admin
  app: `/up` 200, `/login` 200, `/api/version` 200 `{"laravel":"0.2.0"}`;
  enterprise app also returned `/up`, `/login` and `/api/version` 200.
- PostgreSQL 17.12 (127.0.0.1:5432, 2026-12-06): `lps new` + `lps verify`
  completed for **Go Clean**, **Rust Clean**, **Go Enterprise** and
  **Rust Enterprise**. The databases held 9, 9, 27 and 34 public tables; the
  suites refreshed `lps_pg_go_clean_test_1`, `lps_pg_go_enterprise_test_1`,
  `lps_pg_rust_clean_1` and `lps_pg_rust_enterprise_test_1/2`. HTTP smoke on
  both enterprise apps returned 200 for `/up`, `/login` and `/api/version`
  (`{"laravel":"0.2.0"}` on Rust). This closes the 24-combination matrix; RLS
  scope in Go and Rust tenancy remain application-level outside the documented
  policies.
- Enterprise RLS (2026-12-06, PostgreSQL 17.12): a fresh Go Enterprise app ran
  `lps new` green with forward-only migration `0007` and the new job context. Verbose run:
  `TestPostgresRowLevelSecurityIsolatesTenantTables`,
  `TestAnotherTenantCannotSeeEnterpriseRecords`,
  `TestOutgoingWebhookIsSignedAndDelivered` and
  `TestOutgoingWebhookIsTenantScoped` all PASS (`go test ./tests/feature -v`);
  the suite refreshed `lps_pg_go_rls_test_1`. The same template also generated
  and verified a Go Enterprise SQLite app. `starter_api_tokens` remains outside
  RLS by design; see the tenancy docs.
- Rust RLS (PostgreSQL 17.12, 2026-12-06): migration `0008` marked
  `starter_documents`, `starter_notifications`, `starter_approvals`,
  `starter_exports`, `starter_webhook_inbox`, `audit_events` and the generated
  `admin_invoices` table with `relrowsecurity`/`relforcerowsecurity`; the
  session check returned the scope inside the transaction and an empty value
  after `COMMIT`. The template RLS test passes with a non-owner role (reads and
  cross-tenant writes); a generated Rust Enterprise app passed `lps verify`
  (fmt, clippy, test, types, build) on PostgreSQL; the generated resource
  migration called `protect_postgres` and its two tests passed. SQLite and MySQL
  full suites passed, and clippy `-D warnings` stayed green. `customers` was
  removed from the RLS test because the Enterprise composition omits that
  optional table.
- Tenancy preflight (2026-12-06): `lps capabilities add tenancy` read `.env`
  and counted unowned rows. SQLite (2 rows), PostgreSQL 17.12 (3) and MySQL
  8.0.33 (4) returned `conflict` with `starter_notifications: N rows`; after
  updating the rows to organization 1, the same command produced the plan.
  `--dry-run` performed the same read-only check and wrote nothing.
  `go test ./internal/upgrade ./internal/cli` stayed green.
- Signed self-update (2026-12-06): a test `lps` built with an embedded Ed25519
  public key updated itself from a local signed bundle (`update --check` →
  `update-available`; `--yes` replaced the executable). A signature over
  different bytes was rejected and the executable stayed unchanged; an unsigned
  release was reported as `unknown`; a build without a trust anchor refused the
  update; `lps-sign` rejected a mismatched `--expect-public`. `go test
  ./internal/selfupdate ./internal/releasesign ./internal/cli` is green. No
  public release was published.
- Journal and dev runner (2026-12-06): `go test ./internal/install
  ./internal/cli` green. Tests cover a frontend source change rerunning
  frontend+verify, a lockfile change rerunning dependencies and dependents, a
  missing `public/build` output, a journal save failure, a concurrent lock and
  stale-lock recovery, a command timeout, and a real `lps dev` timeout that
  killed the child PID (2s readiness window) and returned a non-zero error.
- Spatie Health (2026-12-06): a generated Go Studio app ran `go test` green
  including `TestHealthEndpointRequiresTheTokenAndRunsChecks` (403 without the
  token, 200 with it, 503 after faking the Database check); the Rust template
  test `the_health_endpoint_requires_its_token` passed on SQLite. `go build`
  compiled the Activitylog, Query Builder and Media Library Go ports against
  go.laravel.com 0.2.0; those ports stay unselected because the native audit,
  documents and query layers already carry the tenant and contract behavior.

- Installer and clean environment (2026-12-06): CI `47620108115` ran
  `lps new` for Go Clean and Rust Clean inside `ubuntu:24.04` containers with
  only build tools, `curl`, `git`, `pkg-config`, `tar`, `tzdata` and `unzip`
- no Go, Rust or Node. The installer downloaded Go 1.27.4, Rust 1.99.0 and
  Node 24.11.0, built, migrated and verified both apps. An empty HOME/PATH run
  on this host installed Go/Node and the second invocation discovered them.
- Docker and platforms (2026-12-06): CI `47620108115` `docker-provisioner`
  started a real Postgres container through `lps new` and verified the app;
  `platform-install` created and verified Go and Rust Clean apps on
  `windows-latest` and `macos-latest`. The Windows Rust job first exposed the
  SQLite in-memory URL; the Clean template now uses a per-process file.
- Full matrix (2026-12-06): CI `47620107834` on `14b5488` passed every job,
  including the 24 backend/profile/database combinations. The first fixed run
  `47619356284` exposed the missing `tzdata` in the clean Rust container and the
  Windows SQLite issue; `14b5488` fixes both.

## Next

1. Simulate disk-full, network interruption and process cancellation for the
   journal; G15.
2. Smoke-test `lps dev` on Windows/macOS (browser opening and per-OS paths);
   G16.
3. Publish a signed release only after explicit owner authorization; then
   verify installed-binary update/downgrade on Windows/macOS.
4. Homologate additional Spatie packages only where a product need exists.
