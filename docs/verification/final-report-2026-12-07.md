# Final stabilization report — 2026-12-07

Repository: `https://github.com/JhonMA82/laravel-project-starter`
Initial HEAD: `047e9f32dac71011f1ba766807512192ba9d7a54`
Reference audit: 2026-12-07 (owner's final stabilization brief)
Verdict: **v1.0 pending acceptance**. The known Clippy regression is fixed and
locally verified; the full 24-combination matrix, the real PostgreSQL negative
matrix, S3Mock, the six-job dev-loop and the acceptance suite must still run on
the pushed candidate. No release, tag, official key or remote secret was
changed.

## 1. Defects confirmed at the audited HEAD

- General verification run
  [47936765551](https://github.com/JhonMA82/laravel-project-starter/actions/runs/47936765551)
  on `047e9f3` failed **8 of 22 jobs**, all on
  `clippy::needless_question_mark` in
  `templates/rust/studio/src/console/storage_inventory.rs:27`.
- The 17/17 acceptance run `47934327059` was on `ebb0ac6`, not on the audited
  code. Acceptance did not compile Rust Studio, so it could not catch the lint.
- `VerifyPostgres` read `CreateDB` and `FORCE RLS` but never checked them; it
  also accepted a missing expected table, schema/database ownership and extra
  grants. The S3 inventory merged only `unowned`, never `missing`; it accepted
  an inventory with no completeness or freshness evidence and replaced the CLI
  context with `context.Background()`.
- `lps dev` exported `PORT`, but Laravel Go and Laravel Rust listen on
  `SERVER_PORT`. A busy port made the readiness URL and the backend disagree.

## 2. Changes

| Area | Change |
| --- | --- |
| Rust Studio | The inventory transaction returns `db::query!(...).await` directly; no `#[allow]`, no relaxed lint and no toolchain change. |
| PostgreSQL gate | Shared `roleProblems` between `CheckPostgresRole` and `VerifyPostgres`: SUPERUSER, BYPASSRLS, CREATEROLE, CREATEDB, database/schema ownership, schema/database CREATE and any membership. Tables are discovered from the live tenant column, checked for RLS, FORCE RLS, owner, DML, TRUNCATE/REFERENCES/TRIGGER, grant option and PUBLIC grants, plus the expected `tenant_isolation`/`tenant_read`/`tenant_insert` policies. Expected tables come from the manifest capabilities; enterprise policies are not demanded from a profile that does not install them. |
| PostgreSQL tests | Unit tests for every role/table/policy rule; real integration tests create a disposable database and prove positive state, each privileged mutation, missing RLS/FORCE/policy/table, ownership transfer, extra/PUBLIC privileges, cross-tenant read/write/update/delete, connection reuse, `SET ROLE`, `DISABLE RLS`, ownership transfer and schema CREATE denial. |
| S3 inventory | `complete`, `generated_at`/`generated_at_unix`, `objects`, `unowned` and `missing` are the shared contract. Both discrepancies block activation; empty `{}`, stale, malformed, duplicate/overlapping, wrong-disk or out-of-scope-prefix files are rejected. For PostgreSQL/MySQL the CLI recomputes both lists from the authoritative document keys in `.lps/migrate.env`, so RLS cannot hide rows. The CLI context is propagated instead of `context.Background()`. Both app commands and `scripts/s3-inventory.sh` emit the new fields. |
| CI matrix | `verification.yml` now runs SQLite, PostgreSQL and MySQL for the eight backend/profile combinations (24 data combinations), plus a `postgres-security` job with the real negative tests. The PostgreSQL matrix uses the correct template per profile. |
| Acceptance | New `studio-verify` job generates, installs and verifies Go/Rust Studio for admin, SaaS and enterprise, so a Studio lint cannot pass acceptance again. `dev-loop` is now Go/Rust × Ubuntu/Windows/macOS. |
| Dev runner | `lps dev` exports `SERVER_PORT`/`SERVER_HOST` alongside `PORT` and `APP_URL`, pinning the listener to the readiness URL. The harness occupies the requested port, proves the documented fallback without killing the foreign listener, checks `/up` and `/login`, requires a graceful stop and port release, and instruments the real browser launcher on Linux/macOS. |
| Docs | This report, `v1-acceptance.md`, the runbook, the S3/tenancy docs and the FTD ledger were updated. The Legacy Removal Gate still passes. |

## 3. Local evidence executed on the final tree

Toolchains: Go `1.27.4`, Rust `1.99.0` via `rust-toolchain.toml`, Node `26.12.1`.

```sh
# Creator
gofmt -l cmd internal                         # empty
go build ./...                                # PASS
go test ./...                                 # PASS
go vet ./...                                  # PASS
go run ./cmd/legacy-check --root .            # PASS: no operational Python/PHP/Composer

# Generated Rust Studio (outside the checkout)
cargo fmt --all -- --check                    # PASS
cargo clippy --locked --all-targets -- -D warnings  # PASS
cargo test --locked                           # 14 passed (9 suites)
npm run types:check                           # PASS
npm run build                                 # PASS
lps verify --target /tmp/lps-rust-inventory   # PASS

# Generated Go Studio (outside the checkout)
go build ./... && go vet ./... && go test ./...  # PASS
lps verify --target /tmp/lps-go-inventory     # PASS

# Real dev cycle, Linux, generated Go/Rust Studio
node scripts/dev-loop-check.mjs --binary ... --target ... --browser-shim
# Go:   {"status":"ok","platform":"linux","backend":"laravel-go","browser":"ok: instrumented launcher"}
# Rust: {"status":"ok","platform":"linux","backend":"laravel-rust","browser":"ok: instrumented launcher"}

# Inventory and PostgreSQL unit gates
go test ./internal/upgrade ./internal/services  # PASS (real-PG tests skip without the env var)
sh -n scripts/s3-inventory.sh                  # PASS
node --check scripts/dev-loop-check.mjs        # PASS
```

The first real dev run failed because the app listened on 8000 while `lps dev`
waited on the selected port; the `SERVER_PORT` fix is what made the two
subsequent Go/Rust cycles pass.

## 4. CI to be executed on the candidate

`verification.yml` (push) must produce the 24/24 data matrix plus
`postgres-security`; `acceptance.yml` (manual dispatch) must produce
`studio-verify` and the six dev-loop jobs on the same SHA. Run ids and results
are added to `v1-acceptance.md` after they exist.

## 5. Gate status

| Gate | Status | Evidence / limit |
| --- | --- | --- |
| G01 Baseline | **PARTIAL** | Audited HEAD failed 8/22; local build/test/vet/gofmt/legacy green. Candidate CI pending. |
| G02 Legacy | **PASS** | `go run ./cmd/legacy-check --root .` passed after removing generated caches; no interpreter dependency added. |
| G03 Installer | **PASS (prior)** | Prior clean-install Go/Rust and local full `lps new` for Go/Rust Studio. Candidate clean-host job pending. |
| G04 Toolchains | **PARTIAL** | Pinned Rust 1.99.0 used for the local proof; Windows/macOS clean-host installation not re-executed in this pass. |
| G05 Services | **PASS (prior, unchanged)** | Prior managed PostgreSQL/MySQL and external PostgreSQL evidence; this pass changed only the gate read, not provisioning. |
| G06 Data | **PARTIAL** | 24/24 workflow added; prior 24-combination evidence is historical. Candidate run pending. |
| G07 Tenancy / RLS | **PARTIAL** | Hardened gate and real negative tests added; unit tests green; real PostgreSQL run pending. |
| G08 Tenancy activation | **PARTIAL** | Complete/missing contract and tests added; S3Mock run pending. |
| G09 Secrets | **PASS (prior, unchanged)** | No secret path changed; migrator files remain 0600 and outside `.env`. |
| G10 Spatie | **PASS (prior)** | No package change. |
| G11 Foundation | **PASS (prior)** | No foundation change. |
| G12 Inertia / UI | **PASS (prior)** | No UI change; local Studio builds passed. |
| G13 Generators | **PASS (prior)** | No generator change; generated Go/Rust Studio compiled. |
| G14 Skills | **PASS (prior, model evaluation NOT RUN)** | No skill change. |
| G15 Journal | **BLOCKED** | Physical ENOSPC and real network cut not executed on this host; executable runbook in `blocked-gates-runbook.md`. |
| G16 Runner | **PARTIAL** | Linux Go/Rust busy-port, `/up`, `/login`, graceful stop, port release and instrumented browser PASS. Windows/macOS CI and a real graphical open pending. |
| G17 Distribution | **PASS (prior)** | No signing change; no public release/tag. |
| G18 Platform | **PARTIAL** | Prior Windows/macOS installs; candidate platform jobs pending. |
| G19 Autonomy / Upstream | **PASS (local + prior)** | Generated apps live outside the checkout and build independently; no upstream change. |
| G20 Coherence | **PARTIAL** | Docs/catalog/runbook updated; final run ids and gate results pending. |

## 6. Deliverables and limits

- Candidate binary: reproduce with `go build -o lps ./cmd/lps`; no official
  release, tag, signing key or remote secret was created.
- The eight Clippy-affected scenarios are expected to pass because the lint is
  removed and the pinned toolchain passes locally; the CI logs are the formal
  proof.
- The 24/24 table and the PostgreSQL/S3/G16 matrices are green only when their
  CI links are attached.
- G15 remains blocked until the physical procedure above produces logs; a unit
  test is not accepted as ENOSPC or a network cut.
- The owner keeps the final decision to accept and publish v1.0.
