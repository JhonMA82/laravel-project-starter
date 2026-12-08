# v1 acceptance — stabilization candidate (2026-12-07)

This section supersedes the corrective snapshot below for the current tree.

- Initial HEAD: `047e9f32dac71011f1ba766807512192ba9d7a54`.
- General verification run
  [47936765551](https://github.com/JhonMA82/laravel-project-starter/actions/runs/47936765551)
  on that HEAD failed **8 of 22 jobs**, all on
  `clippy::needless_question_mark` in Rust Studio.
- The 17/17 acceptance run `47934327059` was on `ebb0ac6`, not on the audited
  HEAD; acceptance did not compile Rust Studio. The final suites now run on the
  same SHA.
- Final code candidate: `1a9c2a1742d01333953a38ff3dc0da3cb07e10e5`.
- Owner decision (2026-12-07): **Arch is the primary platform**; Windows/macOS
  deliverables may wait while Arch works correctly.
- Owner acceptance (2026-12-07): the documented limits were accepted
  explicitly; **v1.0 accepted for Arch**, without a release or tag.
- Verification
  [47962372977](https://github.com/JhonMA82/laravel-project-starter/actions/runs/47962372977):
  **29/29 green**. Includes the 24 data combinations (8 backend/profile ×
  SQLite/PostgreSQL/MySQL), `postgres-security`, and portable
  Ubuntu/Windows/macOS. The eight Rust Studio Clippy scenarios are green.
- Acceptance
  [47962381921](https://github.com/JhonMA82/laravel-project-starter/actions/runs/47962381921):
  **26/26 green**. Includes `studio-verify` Go/Rust admin/SaaS/Enterprise,
  Go/Rust dev-loop on Ubuntu/Windows/macOS, S3Mock, managed PostgreSQL/MySQL,
  clean-install and platform installs.
- Windows Rust dev-loop: busy port 55872 → 55873 and 55901 → 55902, readiness,
  `/up`, non-empty `/login`, `.lps/dev.stop` graceful shutdown, port released.
  The instrumented browser is `not-run` on Windows and `ok` on Linux/macOS; no
  graphical opening is claimed.
- G15 evidence on Arch (executed 2026-12-07): a 32 MiB tmpfs forced real
  ENOSPC during Go/Node extraction; a 768 MiB retry installed Go 1.27.4 and
  Node 24.11.0. A full 256 MiB project volume produced
  `the journal could not be saved: ... install.json.tmp: no space left on device`;
  the previous journal hash was unchanged and the retry succeeded. A CONNECT
  proxy cut `dl.google.com:443`/`nodejs.org:443` after 262,144 bytes
  (`unexpected EOF`); the retry installed both. The managed PostgreSQL
  acceptance exited 0 with the Docker CLI against rootless Podman; a managed
  `lps new` killed after container creation left only `dependencies` in the
  journal, and `lps setup` reconciled the same container/volume with no
  duplicate. The crash injection on a real Docker daemon remains a
  test-environment limit (CI real Docker covers normal services/restart).
- G17 evidence on Arch: a real `lps 0.1.0` candidate built with a test trust
  anchor updated to `0.2.0` from a locally signed bundle; tampered, unsigned,
  wrong-signer, bad-hash and downgrade rejects left the executable intact.
  Test keys only; no release/tag. Logs in
  `docs/verification/evidence/g15-arch-2026-12-07/` and
  `docs/verification/evidence/g17-arch-2026-12-07/`.
- Local evidence: pinned Rust 1.99.0 fmt/clippy/test/types/build and
  `lps verify` PASS for a generated Rust Studio; Go Studio build/vet/test and
  `lps verify` PASS; creator build/test/vet/gofmt/legacy PASS; Linux Go and
  Rust dev cycles PASS; `go test ./internal/selfupdate -v` PASS.
- **Verdict: v1.0 accepted for the primary Arch platform (owner decision,
  2026-12-07).** See [final-report-2026-12-07.md](final-report-2026-12-07.md)
  for the full G01–G20 table. G15/G17 Arch evidence is executed; the accepted
  limits are Rust outgoing webhooks (`partial`), the crash injection on a real
  Docker daemon (the Arch run used Podman's Docker-compatible socket) and the
  deferred Windows/macOS browser/clean-host work. No release/tag was
  published.

---

# Historical snapshot — corrective pass (2026-12-07, code `ebb0ac6`)


Repository: `https://github.com/JhonMA82/laravel-project-starter`
Initial HEAD: `0d8fb0b665a7f11a20637e2c19b60ced3882c8ae` (clean tree)
Corrective work: commits `ed9e81c`, `1d84ec5`, `4f2fa02`, `34c2d2e`, `320d238`, `ac47b6e`, `c7b5b3d`, `4cb5dec`, `1f08b2a`, `d306460`, `e8f0aa9`, `2ab3d8d`, `48cff88`, `ebb0ac6` on `main`; `0c7d223` adds the MySQL test-grant regression test after the green run
Code HEAD: `ebb0ac6` (accepted by run `47934327059`); `0c7d223` is test-only
Acceptance run: `47934327059`, **17/17 jobs green**
CI: [run 47934327059](https://github.com/JhonMA82/laravel-project-starter/actions/runs/47934327059), 17/17 jobs green; prior [run 47888765079](https://github.com/JhonMA82/laravel-project-starter/actions/runs/47888765079) was 22/22
Verdict: **v1.0 pending**. External and managed PostgreSQL, managed MySQL, the
S3 application-driver inventory (Go and Rust), the Linux/Windows/macOS
development cycle, the clean installer, the platform installs, RLS and the
tenancy preflight have executed evidence. The physical journal failure matrix
(G15) and the G16 browser-visual/full per-OS failure matrix remain open. No
v1.0 tag or release is published.

## Corrective gate review

| Gate | Status | Evidence and limits |
| --- | --- | --- |
| G01 Baseline | **PASS** | HEAD `0d8fb0b`, clean tree; `go test ./...`, `go vet ./...`, Windows and macOS cross-builds green; acceptance run 47914016736: 15/15 jobs |
| G02 Legacy | **PASS (prior)** | Prior `legacy-check`; this pass added no interpreter or package-manager runtime dependency |
| G03 Installer | **PASS** | Acceptance run `47934327059`: `clean-install` Go and Rust passed in an Ubuntu container with no Go/Rust/Node; platform apps passed on Windows/macOS |
| G04 Toolchains | **PASS** | Run `47934327059`: clean-install Go/Rust passed after staged extraction and Rustup reuse; `TestFailedGoExtractionKeepsPreviousInstallation`, `TestInstallRustReusesExistingRustupAndKeepsDefault`, `TestInspectUsesTheProjectDirectory` |
| G05 Services | **PASS** | Run `47934327059`: external PostgreSQL 18.7 executed without Docker; managed PostgreSQL and managed MySQL passed the real Docker acceptance for Go and Rust. PostgreSQL uses bootstrap/migrator/application identities and a restricted runtime role; MySQL uses a protected root defaults file, a migrator with scoped test-copy grants, and an application role limited to the application database. Two same-name projects and stop/start reconciliation passed. |
| G06 Data | **PASS (prior)** | 24 combinations on `0d8fb0b`; this pass changed PostgreSQL provisioning and generated tests, so only Go/Rust SaaS PostgreSQL were re-run |
| G07 Tenancy / RLS | **PASS (external path)** | Local Go/Rust SaaS and CI PostgreSQL admin/saas jobs: Go SaaS 8 protected tables and Rust SaaS 6 verified with the exact `.env` DSN; runtime roles `rolsuper=f`, `rolbypassrls=f`, `rolcreatedb=f`; cross-write rejected by PostgreSQL; `SET ROLE`, `ALTER TABLE ... DISABLE RLS` and ownership transfer rejected; Rust and Go RLS tests pass with the migrator connection under FORCE RLS. Managed PostgreSQL path passed the Docker harness; the runtime gate is repeated by `lps verify` |
| G08 Tenancy activation | **PASS** | Local `scopes/0` counting and unreadable directories fail closed. S3 is inventoried by the generated application (`starter:storage:inventory`) with its configured driver and credentials, and by the reviewed `--storage-inventory` fallback from `scripts/s3-inventory.sh`. Run `47934327059` `s3-provisioner` passed, for Go and Rust against S3Mock, the app-driver inventory, the unreachable-disk fail-closed path, the two-unowned-object conflict and the empty plan. Assignment remains a manual, reviewed operation. |
| G09 Secrets | **PASS** | Application/migrator passwords differ; `.lps/migrate.env` mode `0600`; journal has no secret; `docker run` uses `--env-file`; MySQL uses a protected defaults file and never puts the password in argv; the migrator's test-copy grant is scoped and the runtime role receives none; `.env` rewriting quotes values; tests assert no password in argv |
| G10 Spatie | **PASS (prior)** | No package changes in this pass |
| G11 Foundation | **PASS (prior)** | No foundation changes in this pass |
| G12 Inertia / UI | **PASS (prior)** | Captures remain from `0d8fb0b`; no UI change in this pass |
| G13 Generators | **PASS (prior)** | No generator change in this pass |
| G14 Skills | **PASS (prior, model evaluation NOT RUN)** | No skill change in this pass |
| G15 Journal | **BLOCKED (fault injection PASS; physical ENOSPC NOT RUN)** | OS locks, live-owner refusal, abrupt-kill release, corrupt journal, truncated HTTP response, extraction write failure keeping the previous install, concurrent toolchain target serialization, cancellation and output recovery tested. Physical disk-full and a real network cut were not executed; `ulimit -f` was not enforced by this filesystem |
| G16 Runner | **PARTIAL** | Dev-loop **Ubuntu, Windows and macOS PASS** in `47934327059` (the Windows taskkill race is fixed). Readiness, `/up`, `/login`, stop and port release are covered. Browser visual opening and the full per-OS failure matrix (busy port, premature exit, timeout) remain **NOT RUN** |
| G17 Distribution | **PASS (prior)** | No signing change in this pass; no public release |
| G18 Platform | **PASS** | Run `47934327059`: platform-install Windows/macOS Go/Rust and clean-install Go/Rust passed |
| G19 Autonomy / upstream | **PASS** | Generated apps live outside the LPS repo; a Rust app moved directories and worked after restoring the cache-compatible path; embedded paths are a documented clean-rebuild limit |
| G20 Coherence | **PASS** | README, multi-tenancy, upgrade runbook, acceptance and ledger updated; no secret in the documentation; acceptance run `47934327059` green |

## What changed

| Area | Change |
| --- | --- |
| PostgreSQL | Three identities (bootstrap, migrator, application); `secure` stage and `lps verify` use the runtime DSN; fail on superuser, `BYPASSRLS`, privileged membership, table ownership, missing RLS or missing DML |
| Service source | `Resolve` runs before toolchains; `LPS_DATABASE_URL` is authoritative and never falls back to Docker; a generated local DSN may use a container only when no server is listening and Docker is available |
| Journal | Intent before `docker run`, atomic write, explicit corruption/schema errors, reconciliation of stopped containers, project-hash names, legacy-container refusal, no volume deletion |
| Recovery | `flock`/`LockFileEx` project lock (no age-based stealing), lock before preflight, cancellable context from the root command, atomic `.env`/state writes |
| Toolchains | Staged extraction with rollback, atomic Rustup installer, existing Rustup/CARGO_HOME/RUSTUP_HOME reuse, pinned project toolchain inspected from the project directory |
| Storage | Tenancy preflight inventory for S3: the generated app lists its configured disk (`starter:storage:inventory`), fails closed when it cannot, and accepts the reviewed `--storage-inventory` fallback; local `scopes/0` counting and unreadable-directory failure |
| Managed MySQL | Wait for the final TCP server, not the socket-only initialization server; pipe the role SQL through stdin; grant the migrator its numbered test-database copies while keeping the runtime role out of them |
| Dev / harness | Windows `taskkill` race tolerated after readiness; S3 acceptance fills the generated `.env` with the S3Mock settings; three-OS dev loop executed |
| Tests | Go restricted test connection and tenant-scoped fixtures; Rust RLS test uses the connection directly when it is not a superuser; MySQL test-copy grant and wildcard escaping pinned by `services_test.go` |

## Executed evidence

```sh
go test ./...                                   # green
go vet ./...                                    # green
GOOS=windows GOARCH=amd64 go build ./...        # green
GOOS=darwin GOARCH=arm64 go build ./...         # green
LPS_TEST_POSTGRES_DSN=… go test ./internal/services -run TestVerifyPostgres -v
# restricted role: PASS; superuser role: rejected
go test ./internal/services ./internal/upgrade ./internal/cli ./internal/install
# MySQL test-copy grant and S3 application-driver preflight tests: PASS
```

CI `47934327059` on `ebb0ac6`: **17/17 jobs**, including managed PostgreSQL
and managed MySQL for Go/Rust, the S3 application-driver inventory for Go/Rust,
the three-OS dev loop, clean-install and platform installs.

CI `47888765079` on `c7b5b3d`: 22/22 jobs, including the restricted
PostgreSQL provisioning for Go/Rust admin and SaaS and the portable
Ubuntu/Windows/macOS generated apps.

Real PostgreSQL 18.7 on `127.0.0.1:55432`:

- Go Studio Admin SaaS (`lps new --compose-only`, roles provisioned with the
  shipped SQL, `LPS_DATABASE_URL`/`LPS_MIGRATION_DATABASE_URL`):
  `lps setup` completed services → migrate → secure (8 tables) → admin →
  frontend → backend → verify; `lps verify` repeated the gate.
- Rust Studio Admin SaaS: `lps setup` completed the same stages; `secure`
  reported 6 protected tables; `cargo test --locked` passed including
  `tests/rls.rs`.
- Direct SQL with the application DSN:
  unfiltered `select count(*) from starter_documents` → 0; cross-tenant insert
  → `new row violates row-level security policy`; `set role <migrator>` →
  `permission denied`; `disable row level security` and `owner to <app>` →
  `must be owner`.
- Negative gate: temporary `ALTER ROLE <app> SUPERUSER`; `lps verify --fast`
  failed with `the runtime role is a superuser and bypasses every RLS policy`;
  the role was restored to `NOSUPERUSER`.

Real Linux dev cycle on the Go SaaS app:

```text
Application ready at http://127.0.0.1:8000
/up -> 200   /login -> 200   /api/version -> 200
SIGINT -> exit 0; no listeners on 8000/5173; no leftover npm/vite processes
```

## Acceptance harness run

- 2026-12-07, run `47934327059` on `ebb0ac6`: **17/17 green**
  (managed PostgreSQL and MySQL Go/Rust, S3 application-driver inventory
  Go/Rust, dev-loop Ubuntu/Windows/macOS, clean-install Go/Rust,
  platform-install Windows/macOS, build).
  - The run fixed, in order, the MySQL readiness race (socket ping reached the
    initialization server), the MySQL script invocation (a bare path was read
    as a database name), the Rust S3 column (`object_key`, not `path`) and the
    missing scoped grant for the migrator's test-database copies.
- 2026-12-07, run `47919824713` on `f376503`: **15/15 green**
  (Docker Go/Rust, S3, dev-loop Ubuntu/Windows/macOS, clean-install Go/Rust,
  platform-install Windows/macOS, build).
- 2026-12-07, run `47914016736` on `8756cc1`:
  - `docker-provisioner` **Go and Rust: PASS** (managed PostgreSQL, restricted
    role, two same-name projects, stop/start reconciliation).
  - `s3-provisioner`: **PASS** (S3Mock, paginated inventory, fail-closed,
    conflict and empty plan).
  - `clean-install` Go/Rust: **PASS**; `platform-install` Windows/macOS
    Go/Rust: **PASS**; `dev-loop` Ubuntu/Windows: **PASS**.
  - `dev-loop` macOS is queued; it already passed in `47898058107`.
  - The only code defect found by this run was the application password being
    quoted twice in `postgresProvisionSQL`, fixed in `8756cc1`; a real
    PostgreSQL role now authenticates with the generated DSN.
- 2026-12-07, run `47898058107` on `fa95c80`:
  - `dev-loop` **Ubuntu, Windows and macOS: PASS** (real readiness, `/up`,
    `/login`, stop, free port).
  - `clean-install` **Go and Rust: PASS** in the empty Ubuntu container after
    the toolchain staging/Rustup changes.
  - `platform-install` **Windows Go/Rust and macOS Go/Rust: PASS**.
  - `docker-provisioner` and `s3-provisioner` failed on defects fixed in
    `d69bc36`/`3921f25` (the application DSN probe used the original port; the
    S3 image was private; S3 now uses path-style requests). Acceptance run
    `47900547039` on `3921f25` is **queued** at the time of this report.
- No v1.0 tag or release is published.

## Harness coverage

- **Docker**: `scripts/acceptance-docker.sh` + `acceptance.yml`
  `docker-provisioner` (Go/Rust). Executed in run `47934327059` for managed
  PostgreSQL and MySQL; covers the restricted runtime role, the MySQL
  protected defaults file and test-copy grant, two same-name projects and
  restart reconciliation. External PostgreSQL ran without a Docker fallback.
- **Windows/macOS dev**: `scripts/dev-loop-check.mjs` + `acceptance.yml`
  `dev-loop`. Ubuntu, Windows and macOS passed in run `47934327059`; Windows
  process-tree termination tolerates a `taskkill` race after readiness. The
  browser-visual opening and the full per-OS failure matrix are not covered.
- **S3**: `starter:storage:inventory` in the Go and Rust Studio apps plus
  `lps capabilities add tenancy --storage-inventory <file>`. Executed in run
  `47934327059` against S3Mock for both backends: app-driver conflict with two
  unowned objects, unreachable-disk fail-closed, reviewed inventory, and empty
  plan. The app driver reads `path` in Go and `object_key` in Rust.
- The acceptance workflow is `workflow_dispatch`; its logs are attached by run
  id in this report.

## P1 verification (2026-12-07)

- Distribution: `go test ./internal/selfupdate ./internal/releasesign ./internal/cli`
  green; the local signed-bundle and negative cases remain the evidence. No
  public release or trust anchor was published.
- Spatie: decisions per backend recorded in
  `docs/research/spatie-package-audit.md`; Permission and Health remain
  adopted, Activitylog/Media Library/Query Builder are evaluated but not
  selected with functional package tests still **NOT RUN**, and the remaining
  packages have no demonstrated product need.

## Residual limits

1. Managed Docker: PostgreSQL and MySQL Go/Rust passed the real harness in
   `47934327059`; the local host still has no Docker daemon, so the evidence is
   the CI job.
2. Clean-host install after the toolchain staging change: the clean-install
   Go/Rust jobs passed in `47934327059`; an incompatible pre-existing
   toolchain reinstall was not repeated.
3. Windows/macOS dev loop: readiness and shutdown passed on all three; visual
   browser opening and the full per-OS failure matrix still need a graphical
   session or dedicated fault-injection jobs.
4. Physical disk-full and a real network cut: **NOT RUN**. Fault injection
   covers truncated HTTP, write failure, cancellation, abrupt kill, corrupt
   journals and concurrent toolchain installs; `ulimit -f` did not enforce
   FSIZE on this filesystem.
5. S3 inventory: the application-driver inventory and the reviewed fallback
   executed for Go and Rust against S3Mock; assignment remains a manual,
   reviewed operation, not an automated migration.
6. Moving a Rust project with a warm target cache can fail on embedded paths;
   a clean rebuild is required. The generated app itself is relocatable.

Do not publish v1.0 until the blocked mandatory sub-tests have executed
evidence or the owner approves a reduced scope in writing.

---

# Historical snapshot — 2026-12-06

Repository: `https://github.com/JhonMA82/laravel-project-starter`
Initial HEAD: `37f15700dec901b8f5ee2d987b0ced11d62cfbfc`
Code HEAD: `14b5488` (13 commits on top of the initial HEAD; this report is the following commit)
Verdict: **v1.0 pendiente de aceptación**. The clean installer, the real Docker
provisioner, the 24-combination matrix, release installs on Windows/macOS and the
visual comparison now have executed evidence. The per-OS dev-loop smoke test and
the full journal failure matrix remain open.

## 1. What changed

| Area | Main change | Commit |
| --- | --- | --- |
| Data matrix | Rust Studio uses the portable query builder instead of PostgreSQL-only SQL; MySQL and PostgreSQL Clean/Enterprise verified; 24/24 combinations | `eee0e8f` |
| Installer closure | `lps new`/`setup` preflight installs Go, Rustup and Node with consent; managed PATH persists; cross-platform sums; Clean Rust SQLite test URL | `e3ab44d`, `14b5488` |
| Go RLS | Forward-only migration `0007` extends tenant policies to approvals, exports and webhook tables; delivery jobs and inbound webhooks set the tenant | `158fcd1` |
| Rust RLS | Migration `0008`, request transaction middleware, API/webhook scope, generated-resource protection | `1a482dc` |
| Tenancy activation | Fail-closed preflight counts unowned rows and Rust `scopes/0` files; assignment stays manual and reviewed | `a1c705c`, `f3da675`, `f74939a` |
| Signed updates | Ed25519 signature over `checksums.txt`, embedded trust anchors, pinned release, semver downgrade guard, `lps-sign` | `abb08d8` |
| Journal / runner | Content fingerprints, upstream invalidation, output checks, atomic journal, project lock, dev timeout cleanup | `e3d1b35` |
| Spatie | Health Go `0.1.2` and Rust `0.1.5` adopted with token-protected endpoints; other ports assessed | `ca7a5a2` |

Diff: 76 files, +3680/−337 against the initial HEAD.

## 2. Gate matrix

| Gate | Status | Evidence |
| --- | --- | --- |
| G01 Baseline | **PASS** | `go test ./...` and `cargo test --locked` green; `37f1570..14b5488` reviewed; no regenerated product |
| G02 Legacy | **PASS** | `go run ./cmd/legacy-check --root .` → OK; `git ls-files '*.py'` empty |
| G03 Installer | **PASS** | CI `47620108115`: `lps new` created and verified Go Clean and Rust Clean apps inside `ubuntu:24.04` containers with no Go, Rust or Node; the installer downloaded Go 1.27.4, Rust 1.99.0, Node 24.11.0, built, migrated and served each app |
| G04 Toolchains | **PASS** | Same CI run: toolchain downloads, checksums, extraction, Node symlinks, PATH persistence and second-invocation discovery; local empty-HOME/empty-PATH run installed Go 1.27.4 and Node 24.11.0 and found them on the second invocation |
| G05 Services | **PASS** | CI `47620108115` `docker-provisioner`: `lps new --database postgres` started a real container, provisioned the database and left a running, verified app; SQLite, local PostgreSQL 17.12 and local MySQL 8.0.33 also real |
| G06 Data | **PASS** | 24/24 backend/profile/database combinations verified with migrations, tests, build and HTTP |
| G07 Tenancy / RLS | **PASS** | Go RLS on documents, notifications, approvals, exports and webhook tables; Rust RLS on every `scope_id` table; negative tests with a non-owner role; `starter_api_tokens` documented exception |
| G08 Tenancy activation | **PASS** | `lps capabilities add tenancy` refuses when unowned rows/files exist; SQLite, PostgreSQL and MySQL refusals executed; reviewed assignment procedure documented |
| G09 Secrets | **PASS** | Existing secret/redaction tests green; health token generated per project, `.env` 0600, no value in plans/JSON/logs |
| G10 Spatie | **PASS** | Permission Go/Rust; Health Go/Rust adopted and tested; Activitylog/Media/Query Builder Go compile but are not selected (native systems already carry tenancy and contracts); audit updated |
| G11 Foundation | **PASS** | Previous identity/email/API/audit/documents evidence; new Health checks |
| G12 Inertia / UI | **PASS** | Generated Go Studio Admin (SQLite): Playwright 7/7 — desktop access/account/preferences/visual, tablet and mobile visual; Rust Studio Admin: 9 passed, 3 feature-gated skipped; light/dark screenshots at 1440x900, 820x1180 and Pixel 7; no horizontal overflow, theme toggle and keyboard focus work; evidence in `docs/verification/evidence/g12` |
| G13 Generators | **PASS** | Rust `starter:make-resource` generated a tenant table with `protect_postgres`, migration and 2 tests; Go generators from the previous evidence |
| G14 Skills | **PASS** | Tenancy skills and RLS documentation updated to real files/APIs; external model evaluations were **NOT RUN** |
| G15 Journal | **BLOCKED** | Invalidation, output loss, write failure, lock and command-timeout tests green; real disk-full, network interruption and cancellation were **NOT RUN** |
| G16 Runner | **BLOCKED** | Linux readiness timeout kills the process group and exits non-zero; per-OS browser opening (Windows/macOS) was **NOT RUN** |
| G17 Distribution | **PASS** | Valid signed bundle updated a test binary; tampered, unsigned, wrong-signer, bad-hash and no-anchor bundles refused; SBOM and provenance configured; no public release published |
| G18 Platform | **PASS** | CI `47620108115`: the cross-built release binary created and verified Go and Rust Clean apps on `windows-latest` and `macos-latest` (runners have preinstalled toolchains; the clean-container gate covers absence) |
| G19 Autonomy / upstream | **PASS** | Generated apps live outside the repo and do not import LPS at runtime; upstream maintenance is Go-only |
| G20 Coherence | **PASS** | README, catalog, compatibility matrix and Spatie audit updated; Permission Rust contradiction removed; data matrix and profile notes match the catalog |

## 3. Data matrix

| Backend / template / profile | SQLite | PostgreSQL | MySQL |
| --- | --- | --- | --- |
| Go Clean | PASS | PASS | PASS |
| Go Studio Admin | PASS | PASS | PASS |
| Go Studio SaaS | PASS | PASS | PASS |
| Go Studio Enterprise | PASS | PASS | PASS |
| Rust Clean | PASS | PASS | PASS |
| Rust Studio Admin | PASS | PASS | PASS |
| Rust Studio SaaS | PASS | PASS | PASS |
| Rust Studio Enterprise | PASS | PASS | PASS |

Executed 2026-12-06: PostgreSQL 17.12 and MySQL 8.0.33 locally; CI run
`47619349475` (all 24 jobs) then `47620107834` on this HEAD. The first fixed run
`47619356284` exposed the Windows SQLite test URL and the missing tzdata; both are
fixed in `14b5488` and the final acceptance run `47620108115` is green.

## 4. Spatie

| Package | Status | Evidence |
| --- | --- | --- |
| Permission Go/Rust 0.1.3 | adopted | tables, registrar, roles/permissions tests |
| Health Go 0.1.2 | adopted | Database/Cache/Disk checks; 403/200/503 test |
| Health Rust 0.1.5 | adopted | Database/Disk checks; 403/200 on SQLite and PostgreSQL |
| Activitylog Go 0.1.2 | compatible, not selected | `go build` exit 0 with `go.laravel.com 0.2.0`; native audit already carries tenant, redaction, correlation and RLS |
| Media Library Go 0.1.1 | compatible, not selected | `go build` exit 0 after resolving its sums; native documents carry private disks, authorization and quotas |
| Query Builder Go 0.1.0 | compatible, not selected | `go build` exit 0; framework query builder and typed filters already cover the contract |
| Rust ports | declared compatible | `laravel-rust >=0.1.0,<1.0`; not integrated for the same duplication reason |
| Backup, PDF, Schedule Monitor, Response Cache, CSP, Honeypot, Suspicious Login | pending | no product need demonstrated; no integration test |

## 5. Executed evidence (selection)

```sh
go test ./...                                  # creator: green
go run ./cmd/legacy-check --root .             # OK
cargo test --locked                            # Rust Studio: green on SQLite
STARTER_TEST_DATABASE_URL=postgres://… cargo test --locked   # green on PostgreSQL
STARTER_TEST_DATABASE_URL=mysql://… cargo test --locked      # green on MySQL
cargo clippy --locked --all-targets -- -D warnings           # green

# Generated apps
lps new demo --backend rust --template studio-admin --profile enterprise \
  --database postgres --target app --yes --no-start           # dependencies→verify green
lps verify --target app                                       # fmt/clippy/test/types/build green

# Clean host / container (CI: 47620108115)
# ubuntu:24.04 with only build-essential, ca-certificates, git, pkg-config,
# tar, tzdata, unzip; no Go, Rust or Node
lps new demo --backend go   --template clean --profile clean --database sqlite --yes --no-start
lps new demo --backend rust --template clean --profile clean --database sqlite --yes --no-start
lps verify --target demo
# empty HOME + empty PATH: installed Go 1.27.4 and Node 24.11.0, found them again
HOME=/tmp/clean-home PATH=/tmp/empty lps doctor --fix --yes --backend go
HOME=/tmp/clean-home PATH=/tmp/empty lps doctor --backend go

# Visual (generated from this HEAD, SQLite)
cd /home/you/lps-g12/go   && npx playwright test   # 7 passed
cd /home/you/lps-g12/rust && npx playwright test   # 9 passed, 3 feature-gated skipped
# screenshots: docs/verification/evidence/g12/{go,rust}/{desktop,tablet,mobile}

# RLS
go test ./tests/feature -run 'TestPostgresRowLevelSecurity|TestOutgoingWebhook' -v
cargo test --locked --test rls                                # non-owner role, cross-tenant writes

# Tenancy preflight
lps capabilities add tenancy --target app --dry-run --json    # conflict with row counts
# after assigning ownership: plan produced

# Signed update
lps update --check --api-base http://127.0.0.1:18090          # update-available
lps update --yes   --api-base http://127.0.0.1:18090          # replaced the test binary
# tampered signature, unsigned release, no trust anchor → refused
```

## 6. Residual risks

The clean-environment installer, the real Docker provisioner, the Windows/macOS
installs and the visual comparison are closed. The gates that remain open:

1. **Journal failure matrix**: disk-full, network interruption and cancellation
   were not simulated; only write failure, locks, invalidation and timeouts. G15
   stays BLOCKED.
2. **Per-OS dev loop**: `lps dev` and browser opening were only smoke-tested on
   Linux. G16 stays BLOCKED.
3. **Spatie breadth**: only Health was newly adopted. Activitylog, Media Library
   and Query Builder are compatible but duplicate native contracts; backup, PDF
   and the remaining packages have no demonstrated product need yet.
4. **Release channel**: no public release was published (authorization required).
   The signing workflow and local signed-bundle evidence are ready.

## 7. How to reproduce the clean-room case

1. Use a disposable VM or container image with no Go, Rust, Node/npm, Docker.
2. Copy the release binary and run `lps new` with a Studio profile, SQLite first,
   then PostgreSQL/MySQL.
3. Record every download, checksum, PATH change and the second invocation.
4. Repeat with a preinstalled but incompatible toolchain and with a skipped
   consent; verify it fails closed and resumes.

## 8. How to publish a signed release (after authorization)

1. Generate keys with `lps-sign keygen`; store the private seed as
   `LPS_RELEASE_SIGNING_KEY` and the public key as `LPS_RELEASE_PUBLIC_KEY`.
2. Tag `vX.Y.Z`; the workflow requires both values, GoReleaser signs
   `checksums.txt`, the signer self-checks with `--expect-public`, and the
   workflow verifies the manifest and attests provenance.
3. Install the published binary, run `lps update --check`, then `--yes`; verify a
   downgrade and an unsigned mirror are refused.

## 9. Verdict

The 24 data combinations, both RLS implementations, the clean installer in
Ubuntu containers, the real Docker provisioner, the Windows/macOS release
installs, the visual comparison, the tenancy preflight, the signed update path
and the Spatie Health integration have executed evidence. The full journal failure
matrix (G15) and the per-OS dev-loop smoke test (G16) are **NOT RUN**. Therefore:

**v1.0 pendiente de aceptación.** Do not publish a v1.0 tag until G15 and G16 have
executed evidence or the owner approves a reduced scope in writing.
