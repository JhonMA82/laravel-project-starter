# Final report — corrective closure — 2026-12-05

## Starting point

- Audited commit: `dc9aedb5bdefb47782152b724a47b3de74b967ec` (HEAD at the start of this run).
- Branch: `main` (open in this workspace; no branch question).
- Spec: `02-DOCS/wiki/sdd/specs/v1-closure.md`; ledger: `02-DOCS/wiki/sdd/progress/v1-closure.md`.
- Environment: Linux x64, Go 1.27, Rust 1.100, Node 26/npm 12, Docker CLI without a daemon, no PostgreSQL/MySQL server.
- Baseline before edits: `go build ./...`, `go vet ./...` and `go test ./...` green; Python upstream/generator/E2E tooling still present.

## Findings and status

| Priority | Finding | Status | Correction and evidence |
| --- | --- | --- | --- |
| P0 | `APP_KEY` written to `.env.example`; plans serialized secrets | **implemented and verified** | `Plan` now carries only public values and secret key names; `Apply` materializes a random key and unique DSN. `go test ./internal/compose -run 'Secret|Apply'`; `.env` is `0600`; two projects differ. |
| P0 | `starter:starter` DSNs | **implemented and verified** | Random per-project user/password/database; `.env.example` uses `APP_DB_USER/APP_DB_PASSWORD/APP_DB_NAME`. Redaction helper `internal/redact` with tests. |
| P0 | `lps new` only composes; `setup` manual | **implemented and verified (Go)** | `lps new` runs install→services→migrate→admin→frontend→backend→verify. Executed Go Clean (123 s) and Go Studio Admin (111 s); `.lps/install.json`; `setup --json` returns one envelope and a resume skipped all stages. |
| P0 | `doctor --fix` only prints; both toolchains required | **implemented; installers fake-tested** | `internal/envmgr` derives requirements from backend/DB; `doctor --backend go` never requires Rust; `--fix` downloads and SHA-256-verifies Go/Rust, honors consent and `--dry-run`. Fake HTTP/runner tests pass; a real missing-tool install was not executed because both toolchains exist here. |
| P0 | Operational Python in CLI, generators, E2E | **implemented and verified** | Upstream maintenance ported to `lps upstream`; Rust generators are native `starter:make-*` commands; both E2E servers are Node ESM; `go run ./cmd/legacy-check --root .` passes and `git ls-files '*.py'` is empty. |
| P0 | Legacy Rust starter identity | **implemented and verified** | Names, package, compose service, UI branding, Playwright temp prefix and `patch.go` references removed; `legacy-check` fails on their return. |
| P0 | PostgreSQL/MySQL unverified; tenancy incomplete | **partially implemented / blocked** | SQLite is real; PostgreSQL/MySQL can reuse a reachable server or start a pinned container with unique creds, journal and readiness (`internal/services` tests). A CI PostgreSQL matrix was added but not executed here; RLS and PostgreSQL migrations were not run, so PostgreSQL remains unverified. RLS context is **not implemented**. |
| P1 | Spatie only Permission adopted | **partial** | Go and Rust Permission 0.1.3 remain adopted and tested. Other candidates remain audited-only; no new package is claimed. |
| P1 | Go missing registration/reset/verification/API | **implemented and verified** | Registration switch, email verification, password reset, bearer `/api/v1/me`, `/api/v1/documents`, download, rate limit and `docs/api/openapi.yaml`. Generated Go Studio `go test ./...` passed; API tests assert 401/revocation. |
| P1 | Separate full frontend trees | **implemented and verified** | `templates/_shared/studio` is canonical; Go/Rust trees keep only documented overlays. `TestStudioUsesSharedFrontendWithBackendOverlays`; generated Studio `npm ci`, `types:check`, `build` passed. |
| P1 | Rust 0.1.4 vs official 0.2.0 | **implemented and verified** | Both templates pin `laravel-rust = "=0.2.0"`; the migrations macro moved to module level. `cargo check/clippy/test --locked` passed; generated Clean and Studio SQLite apps pass `cargo check --locked`. |
| P1 | `lps update` only checked tags | **implemented; fake release tested** | `internal/selfupdate` compares semver, selects OS/arch, verifies `checksums.txt`, atomically replaces, refuses package-manager paths. `go test ./internal/selfupdate`. |
| P1 | `dev` did not supervise early exit/Windows browser | **implemented and verified** | Child exit before readiness returns an error (`TestDevReportsEarlyExit`); browser launch uses xdg-open/open/rundll32 and never claims success on failure. |
| P1 | `setup --json` emitted early success and mixed stdout | **implemented and verified** | Single final envelope; progress to stderr; `TestSetupJSONEmitsOneFinalEnvelope`. |
| P1 | Rust generators asymmetric | **implemented and verified** | Native `starter:make-module/resource/dashboard/page` with dry-run, lock, rollback and rustfmt; `cargo clippy -D warnings`; a copied app generated Procurement/Supplier and its migration/401/403 tests passed. |
| P2 | MySQL/Windows/macOS/distribution | **not run** | No MySQL server, macOS or Windows runner in this environment. The catalog keeps these combinations unverified/unsupported; no support is claimed. |

## Commands actually executed

Creator:

```sh
go build ./...
go vet ./...
go test ./...
go run ./cmd/legacy-check --root .
```

Result: all pass. `go test ./...` covers catalog, CLI, compose, envmgr, install, legacy, redact, selfupdate, services, upgrade and upstream.

Full installation (Go):

```sh
lps new Demo --backend go --template clean --profile clean --database sqlite --target /tmp/lps-e2e --yes --no-start
lps new Studio --backend go --template studio-admin --profile admin --database sqlite --target /tmp/lps-studio --yes --no-start
STARTER_ADMIN_NAME=... lps new Studio ... # admin created
lps setup --target /tmp/lps-e2e --no-start --json
```

Result: 123 s and 111 s; every stage `done`; resume `skipped`; one JSON envelope; the admin password is absent from `.env` (grep count 0).

Generated Go Studio:

```sh
go test ./...
go vet ./...
npm run types:check
npm run build
npm run test:e2e
```

Result: tests and vet pass; Playwright 7/7 passed (desktop, tablet, mobile) with `tools/e2e-server.mjs`, no Python. Rust Studio E2E: 9 passed, 3 skipped.

Rust 0.2:

```sh
cargo check --locked
cargo clippy --locked --all-targets -- -D warnings
cargo test --locked
```

Result: Studio tests, clippy and check pass; the Clean template check passes. The Clean template test binary needs a configured database, so the test suite is run in the generated app with its own `.env`, not in the bare template.

Native Rust generator:

```sh
cargo run -- starter:make-module procurement --label Procurement --dry-run
cargo run -- starter:make-resource Supplier --module procurement --fields '...' --audit --dry-run
# remove --dry-run, then:
cargo clippy --locked --all-targets -- -D warnings
cargo test --locked
```

Result: dry-run listed exactly the expected files; real generation produced catalog/registry/migration/contract/test; the two generated tests passed.

Frontend:

```sh
npm ci
npm run types:check
npm run build
```

Result: pass in a generated Studio app using the shared frontend.

Upstream:

```sh
lps upstream status
lps upstream check --source laravel-go-framework
lps upstream plan --source studio-admin-next
lps upstream sync --source studio-admin-next
```

Result: status/plan/sync work; Go module versions normalize `v0.2.0`; a dry-run sync reports 0 writes/0 conflicts.

Self-update:

```sh
go test ./internal/selfupdate
lps update --check --json   # against a fake release API in the test
```

Result: checksum mismatch and dry-run tests pass; no public release was published.

## Not executed / blocked

- PostgreSQL migrations, RLS, two-organization isolation on a real server: no local server and no Docker daemon. CI job `postgres` was added but has not run.
- MySQL, Windows and macOS: no runner/service here.
- Real toolchain installation from `doctor --fix`: both Go and Rust are present; only fake-download tests ran.
- Real GitHub release update: no published release; only synthetic assets tested.
- Rust Studio Playwright: **9 passed, 3 skipped** (`otp`, `realtime`, `social-ui`) with `tools/e2e-server.mjs`; no Python. The app was generated with the shared frontend, `npm ci`, `npm run build` and `cargo build --locked`.
- Visual fidelity against upstream screenshots: not re-captured in this run.
- Spatie packages beyond Permission: audited, not adopted.

## Acceptance statement

The blocking install path, secret separation, Python removal, selective environment manager, Go/Rust 0.2 compilation, shared frontend and Go API/auth flows are implemented and evidenced. PostgreSQL/RLS, MySQL, Windows/macOS and visual homologation are **not** complete; they are reported as pending, not as supported.

## Update 2026-12-06 (UTC) — evidence executed after this report

- CI `47597016872`: all 14 jobs green, including `postgres` go/rust admin+saas,
  portable ubuntu/macos/windows, and generated SQLite apps. PostgreSQL
  migrations and generated tests now ran on a real server.
- Local PostgreSQL 18.7: Go Studio Admin completed `lps new`; `go test ./...`
  created and used `app_test_1` (28 tables).
- Playwright without Python: Go Studio Admin 7/7 passed; Rust Studio Admin
  9 passed, 3 skipped; desktop/tablet/mobile light and dark screenshots
  captured. The Go suite also passed 7/7 against PostgreSQL after the E2E
  runner learned `STARTER_E2E_DATABASE_URL`.
- PostgreSQL RLS (AC10) is implemented in Go: `FORCE ROW LEVEL SECURITY` on
  documents and notifications, tenant-scoped audit reads, and `SET LOCAL`
  inside a per-request transaction. The non-owner-role test passes and fails
  when RLS is disabled. Rust keeps application-level isolation by decision.
- MySQL 8.0.33 and CI run 47601555796: Go clean, Go Studio
  Admin/SaaS/Enterprise and Rust clean passed `lps new` + `lps verify`; tests
  used real MySQL databases. Rust Studio MySQL stays in progress because its
  raw SQL uses PostgreSQL `ON CONFLICT`/`RETURNING`.
- Still open: Rust Studio MySQL, release installs, and additional Spatie
  homologation.
