# Final stabilization report — 2026-12-07

Repository: `https://github.com/JhonMA82/laravel-project-starter`
Initial HEAD: `047e9f32dac71011f1ba766807512192ba9d7a54`
Final code candidate: `1a9c2a1742d01333953a38ff3dc0da3cb07e10e5`
Owner decision (2026-12-07): **Arch is the primary platform**; Windows/macOS
deliverables may wait while Arch works correctly.
Owner acceptance (2026-12-07): the documented limits were accepted explicitly.
Verdict: **v1.0 accepted for the primary Arch platform**. The candidate suites
are green (29/29 verification, 26/26 acceptance); the physical G15
ENOSPC/network/journal/service-crash cases are executed on Arch, and the
candidate signed update (G17) passed with a test key. The accepted limits are:
Rust outgoing webhooks (`partial`), the crash injection on a real Docker daemon
(the Arch run used the Docker CLI against rootless Podman), and the deferred
Windows/macOS browser and clean-host work. No release, tag, official key or
remote secret was changed.

## 1. Defects confirmed at the audited HEAD

- General verification run
  [47936765551](https://github.com/JhonMA82/laravel-project-starter/actions/runs/47936765551)
  on `047e9f3` failed **8 of 22 jobs**, all on
  `clippy::needless_question_mark` in
  `templates/rust/studio/src/console/storage_inventory.rs:27`.
- The 17/17 acceptance run `47934327059` was on `ebb0ac6`, not on the audited
  code. Acceptance did not compile Rust Studio, so it could not catch the lint.
- `VerifyPostgres` read `CreateDB` and `FORCE RLS` but never checked them; it
  accepted missing expected tables, schema/database ownership and extra grants.
- The S3 inventory merged only `unowned`, never `missing`; it accepted a file
  with no completeness or freshness evidence and replaced the CLI context with
  `context.Background()`.
- `lps dev` exported `PORT`, but both frameworks listen on `SERVER_PORT`.
- The expanded Enterprise PostgreSQL matrix exposed two real gaps: the Go
  webhook tests inserted tenant rows without opening the RLS transaction, and
  the gate demanded outgoing webhook tables that Rust does not install. Rust
  implements signed inbound webhooks only; the catalog now marks the capability
  `partial` instead of claiming outgoing delivery.

## 2. Changes

| Area | Change |
| --- | --- |
| Rust Studio | The inventory transaction returns `db::query!(...).await` directly; no `#[allow]`, no relaxed lint and no toolchain change. |
| PostgreSQL gate | Shared role rules: SUPERUSER, BYPASSRLS, CREATEROLE, CREATEDB, database/schema ownership, schema/database CREATE and any membership. Live tenant-table discovery plus RLS, FORCE RLS, owner, DML, TRUNCATE/REFERENCES/TRIGGER, grant option, PUBLIC grants and expected `tenant_isolation`/`tenant_read`/`tenant_insert` policies. Expected tables follow backend and capabilities. |
| PostgreSQL tests | Unit tests for every role/table/policy rule; disposable-database integration tests for positive state, each privileged mutation, missing RLS/FORCE/policy/table, ownership transfer, extra/PUBLIC privileges, cross-tenant DML, connection reuse, `SET ROLE`, `DISABLE RLS`, ownership transfer and schema CREATE denial. |
| S3 inventory | `complete`, `generated_at`/`generated_at_unix`, `objects`, `unowned`, `missing`; empty/stale/malformed/overlapping/wrong-prefix files are rejected; PostgreSQL/MySQL recount from the migrator connection so RLS cannot hide rows; both app commands and `scripts/s3-inventory.sh` emit the contract. |
| CI | 24 data combinations (8 backend/profile × SQLite/PostgreSQL/MySQL), `postgres-security`, `studio-verify` for both backends, Go/Rust × Ubuntu/Windows/macOS dev-loop, S3Mock, managed Docker and platform installs. |
| Dev runner | `SERVER_PORT`/`SERVER_HOST` pin the readiness URL; Windows uses the documented `.lps/dev.stop` control file and `lps dev` owns the shutdown; the Rust queue builds in `target/queue` so the server executable is not locked; the harness proves busy-port fallback, `/up`, non-empty `/login`, graceful stop, port release and one instrumented browser call. |
| Enterprise webhooks | Go tests open `tenant.WithDBTenant` for direct tenant inserts/reads; Rust expected tables are inbound-only; the catalog records the Rust outgoing gap as `partial` and owner-pending. |

## 3. Candidate evidence

### Verification — run [47962372977](https://github.com/JhonMA82/laravel-project-starter/actions/runs/47962372977), SHA `1a9c2a1`, **29/29 green**

| Suites | Result |
| --- | --- |
| Creator (build, test, vet, legacy, catalog, doctor) | PASS |
| SQLite 8 backend/profile combinations | 8/8 PASS |
| PostgreSQL 8 backend/profile combinations | 8/8 PASS |
| MySQL 8 backend/profile combinations | 8/8 PASS |
| `postgres-security` (real disposable database) | PASS: positive gate, CREATEDB, SUPERUSER, BYPASSRLS, membership, missing RLS, missing FORCE RLS, missing policy, missing table, runtime-owned table, extra privilege, PUBLIC privilege, database owner, schema CREATE, cross-tenant isolation, SET ROLE/DISABLE RLS/ownership/schema denial |
| Portable Ubuntu/Windows/macOS (catalog + dev failure paths) | 3/3 PASS |

The eight previously failing Rust Studio scenarios are green:
SQLite admin/saas/enterprise, MySQL admin/saas/enterprise and PostgreSQL
admin/saas (and the acceptance `studio-verify` Rust admin/saas/enterprise).

### Acceptance — run [47962381921](https://github.com/JhonMA82/laravel-project-starter/actions/runs/47962381921), SHA `1a9c2a1`, **26/26 green**

| Suite | Result |
| --- | --- |
| Cross-build Linux/Windows/macOS creator | 3/3 PASS |
| `clean-install` Go/Rust in an empty Ubuntu container | 2/2 PASS |
| `studio-verify` Go/Rust admin/SaaS/Enterprise | 6/6 PASS |
| `dev-loop` Go/Rust × Ubuntu/Windows/macOS | 6/6 PASS |
| Managed Docker PostgreSQL/MySQL Go/Rust | 4/4 PASS |
| Platform installs Windows/macOS Go/Rust | 4/4 PASS |
| S3Mock app-driver inventory + reviewed fallback | PASS |

Windows Rust log excerpt (job `147128104231`):

```text
port 55872 is busy; using 55873
Application ready at http://127.0.0.1:55873
{"status":"ok","platform":"win32","backend":"laravel-rust","port":"http://127.0.0.1:55873","browser":null}
port 55901 is busy; using 55902
Application ready at http://127.0.0.1:55902
{"status":"ok","platform":"win32","backend":"laravel-rust","port":"http://127.0.0.1:55902","browser":"not-run: no cross-platform instrumented launcher for rundll32"}
```

The Linux/macOS instrumented browser check reports `ok`; Windows reports
`not-run`, never a false PASS. The graphical browser itself was not opened in
CI.

### Local evidence on the final tree

```sh
gofmt -l cmd internal                         # empty
go build ./...                                # PASS
go test ./...                                 # PASS
go vet ./...                                  # PASS
go run ./cmd/legacy-check --root .            # PASS

# Generated Rust Studio, pinned 1.99.0
cargo fmt --all -- --check                    # PASS
cargo clippy --locked --all-targets -- -D warnings  # PASS
cargo test --locked                           # 14 passed (9 suites)
npm run types:check && npm run build          # PASS
lps verify --target /tmp/lps-rust-inventory   # PASS

# Generated Go Studio
go build ./... && go vet ./... && go test ./...  # PASS
lps verify --target /tmp/lps-go-inventory     # PASS
go test ./tests/feature -run 'TestOutgoingWebhook|TestRegisteringAnOutgoing' # PASS

# Real dev cycles, Linux
node scripts/dev-loop-check.mjs ...           # Go/Rust PASS, browser shim ok
```

### G15 physical failures on Arch (executed 2026-12-07)

- **ENOSPC at toolchain extraction:** a 32 MiB tmpfs with a fresh `HOME` ran
  `lps doctor --backend go --fix --yes`; Go and Node extraction both failed
  with `no space left on device`, and no completed `go/bin/go` remained. A
  768 MiB tmpfs retry installed Go 1.27.4 and Node 24.11.0.
- **ENOSPC at the project journal:** a 256 MiB tmpfs held a generated app; after
  filling it, `lps setup --force` reported
  `services finished but the journal could not be saved: write .../install.json.tmp: no space left on device`.
  The previous `install.json` hash was unchanged; after freeing space the same
  command exited 0 and wrote the new state.
- **Real network cut:** a CONNECT proxy tunnelled then destroyed
  `dl.google.com:443` and `nodejs.org:443` after 262,144 bytes. The installer
  failed with `unexpected EOF` and left no partial Go. With the proxy removed,
  the retry installed Go 1.27.4 and Node 24.11.0.
- **Docker service crash:** the normal managed PostgreSQL acceptance
  (`scripts/acceptance-docker.sh /tmp/lps-g15 go postgres`) exited 0 with the
  Docker CLI against rootless Podman. A `lps new` managed PostgreSQL run was
  killed with `SIGKILL` after the container appeared and before the services
  stage saved state; the journal held only `dependencies`. `lps setup` reran
  with exit 0, kept the same container and volume and recorded
  `services`/`migrate`/`secure`; no duplicate was created. The Arch run used
  Podman's Docker-compatible socket because the Docker daemon is inactive; the
  crash injection on a real Docker daemon remains a residual test-environment
  limit. Logs: `docs/verification/evidence/g15-arch-2026-12-07/`.

### G17 candidate signed update on Arch

A real `lps 0.1.0` candidate built with a test trust anchor was updated to
`0.2.0` from a local signed bundle (`checksums.txt` + Ed25519 signature) and
the replaced binary reported commit `g17`. A tampered manifest, unsigned
release, wrong signer, incorrect archive hash and downgrade were all refused
without changing the executable. Test keys only; no official key, release or
tag. Logs and the test public key/checksums/signature:
`docs/verification/evidence/g17-arch-2026-12-07/`.

## 4. Gate status

| Gate | Status | Evidence / limit |
| --- | --- | --- |
| G01 Baseline | **PASS** | Initial failure reproduced; final verification 29/29 and local build/test/vet/gofmt/legacy. |
| G02 Legacy | **PASS** | `legacy-check` green; no interpreter dependency added; new report is reviewed historical evidence. |
| G03 Installer | **PASS** | Acceptance clean-install Go/Rust and local full `lps new` for Go/Rust Studio. |
| G04 Toolchains | **PARTIAL** | Clean Ubuntu container and platform installs pass; Windows/macOS clean-host runs without preinstalled Go/Rust/Node were not re-executed. |
| G05 Services | **PASS** | Managed PostgreSQL/MySQL Go/Rust in acceptance; external PostgreSQL 8/8; S3Mock. |
| G06 Data | **PASS** | 24/24 data combinations in verification run `47962372977`. |
| G07 Tenancy / RLS | **PASS** | 8/8 PostgreSQL matrix plus real `postgres-security` positive/negative suite. |
| G08 Tenancy activation | **PASS** | S3Mock app-driver inventory, reviewed fallback, missing/unowned unit coverage and fresh-evidence rejection. |
| G09 Secrets | **PASS** | Runtime/migrator separation, revokes before grants, `.lps/migrate.env` 0600, no secret in argv/logs; acceptance managed jobs. |
| G10 Spatie | **PASS (prior)** | No package change in this pass. |
| G11 Foundation | **PARTIAL** | Studio Go/Rust admin/SaaS/Enterprise pass; Rust implements signed inbound webhooks only. Outgoing Rust delivery is owner-pending. |
| G12 Inertia / UI | **PASS (prior)** | No UI change; Studio builds and prior visual evidence remain. |
| G13 Generators | **PASS (prior)** | No generator change; generated apps and tests pass. |
| G14 Skills | **PASS (prior, model evaluation NOT RUN)** | No skill change. |
| G15 Journal | **PASS (Arch)** | Physical ENOSPC at toolchain extraction and at the project journal, real proxy network cut, and the managed-service crash/reconcile case executed on Arch. The service crash used the Docker CLI against rootless Podman because the Docker daemon is inactive; real-Docker crash injection remains a test-environment limit. |
| G16 Runner | **PARTIAL** | 6/6 dev-loop jobs green on three OS; Windows browser instrumented check not run and no real graphical open. |
| G17 Distribution | **PASS (Arch)** | Candidate `0.1.0` updated to `0.2.0` from a locally signed test bundle; tampered, unsigned, wrong-key, bad-hash and downgrade rejects left the executable intact. Test keys only; no release/tag. |
| G18 Platform | **PASS** | Platform installs Windows/macOS Go/Rust and clean-install Go/Rust. |
| G19 Autonomy / Upstream | **PASS** | Generated apps live outside the checkout; local and CI installs run independently. |
| G20 Coherence | **PASS** | README, catalog, tenancy docs, runbooks and this report match the executed evidence; the Rust outgoing gap is recorded as `partial`. |

## 5. Accepted residual limits (owner decision 2026-12-07)

The owner accepted these limits explicitly; they remain post-v1 work, not
open v1 acceptance blockers.

1. **G15 Arch evidence:** toolchain-extraction ENOSPC, project-journal ENOSPC
   with the previous state intact, a real proxy network cut and the
   managed-service crash/reconcile case all passed. The crash used the Docker
   CLI against rootless Podman; the real Docker daemon crash injection remains
   a test-environment limit (CI `docker-provisioner` covers real Docker normal
   services/restart).
2. **G16 Windows browser:** the six dev-loop jobs pass, including Windows
   Go/Rust, but the instrumented browser check is `not-run` on Windows and no
   real graphical opening was performed. G16 stays PARTIAL until the owner
   accepts the limitation or a graphical session executes it.
3. **Rust outgoing webhooks:** signed inbound webhooks are implemented and
   verified; the outgoing endpoint/delivery tables are Go-only. The catalog
   marks `webhooks` as `partial`; this is an owner decision, not a silent scope
   reduction.
4. **G17 candidate bundle:** the candidate signed update and all five negative
   rejects passed on Arch with test keys; no release, tag or official key was
   created. A public-channel update is still not claimed.
5. **G04 clean Windows/macOS host:** the clean Ubuntu container and platform
   installs pass; Windows/macOS runners still carry preinstalled toolchains, so
   a fully clean Windows/macOS host is NOT RUN.

## 6. Verdict and deliverables

- Candidate binary: reproduce with `go build -o lps ./cmd/lps`; the acceptance
  run contains the Linux/Windows/macOS cross-builds. No release or tag was
  published.
- Candidate suites: verification **29/29**, acceptance **26/26**, both on
  `1a9c2a1`.
- **Verdict: v1.0 accepted for the primary Arch platform (owner decision,
  2026-12-07).** The code and suites are green; G15 physical/journal/network and
  the service crash/reconcile ran on Arch; G17 candidate signed update ran on
  Arch. The accepted limits are Rust outgoing webhooks, the crash injection on
  a real Docker daemon, and the deferred Windows/macOS browser/clean-host work.
  No release or tag was published; no PASS is claimed for an unexecuted test.
