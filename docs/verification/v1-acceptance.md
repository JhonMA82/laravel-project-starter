# v1 acceptance report — 2026-12-06

Repository: `https://github.com/JhonMA82/laravel-project-starter`
Initial HEAD: `37f15700dec901b8f5ee2d987b0ced11d62cfbfc`
Code HEAD: `ca7a5a2` (nine commits on top of the initial HEAD; this report is the following commit)
Verdict: **v1.0 pendiente de aceptación**. The product works on the tested paths, but
the clean-environment installer, the real Docker provisioner, release installs on
Windows/macOS and the visual fidelity comparison remain without executed evidence.

## 1. What changed

| Area | Main change | Commit |
| --- | --- | --- |
| Data matrix | Rust Studio uses the portable query builder instead of PostgreSQL-only SQL; MySQL and PostgreSQL Clean/Enterprise verified; 24/24 combinations | `eee0e8f` |
| Go RLS | Forward-only migration `0007` extends tenant policies to approvals, exports and webhook tables; delivery jobs and inbound webhooks set the tenant | `158fcd1` |
| Rust RLS | Migration `0008`, request transaction middleware, API/webhook scope, generated-resource protection | `1a482dc` |
| Tenancy activation | Fail-closed preflight counts unowned rows and Rust `scopes/0` files; assignment stays manual and reviewed | `a1c705c`, `f3da675`, `f74939a` |
| Signed updates | Ed25519 signature over `checksums.txt`, embedded trust anchors, pinned release, semver downgrade guard, `lps-sign` | `abb08d8` |
| Journal / runner | Content fingerprints, upstream invalidation, output checks, atomic journal, project lock, dev timeout cleanup | `e3d1b35` |
| Spatie | Health Go `0.1.2` and Rust `0.1.5` adopted with token-protected endpoints; other ports assessed | `ca7a5a2` |

Diff: 66 files, +2958/−313 against the initial HEAD.

## 2. Gate matrix

| Gate | Status | Evidence |
| --- | --- | --- |
| G01 Baseline | **PASS** | `go test ./...` and `cargo test --locked` green; `37f1570..ca7a5a2` reviewed; no regenerated product |
| G02 Legacy | **PASS** | `go run ./cmd/legacy-check --root .` → OK; `git ls-files '*.py'` empty |
| G03 Installer | **BLOCKED** | `lps new` completes on this host; no disposable host with Go/Rust/Node removed from PATH and user dirs |
| G04 Toolchains | **BLOCKED** | Go/Rust selected and used; real Node/npm and missing-toolchain installs were not executed; Node/Docker remain manual |
| G05 Services | **BLOCKED** | SQLite, local PostgreSQL 17.12 and local MySQL 8.0.33 real; real Docker provisioner not executed (daemon unavailable); `performInstall` still derives Docker from the database |
| G06 Data | **PASS** | 24/24 backend/profile/database combinations verified with migrations, tests, build and HTTP |
| G07 Tenancy / RLS | **PASS** | Go RLS on documents, notifications, approvals, exports and webhook tables; Rust RLS on every `scope_id` table; negative tests with a non-owner role; `starter_api_tokens` documented exception |
| G08 Tenancy activation | **PASS** | `lps capabilities add tenancy` refuses when unowned rows/files exist; SQLite, PostgreSQL and MySQL refusals executed; reviewed assignment procedure documented |
| G09 Secrets | **PASS** | Existing secret/redaction tests green; health token generated per project, `.env` 0600, no value in plans/JSON/logs |
| G10 Spatie | **PASS** | Permission Go/Rust; Health Go/Rust adopted and tested; Activitylog/Media/Query Builder Go compile but are not selected (native systems already carry tenancy and contracts); audit updated |
| G11 Foundation | **PASS** | Previous identity/email/API/audit/documents evidence; new Health checks |
| G12 Inertia / UI | **BLOCKED** | Contract tests, typecheck and builds green; Playwright evidence from earlier runs; visual fidelity comparison for this HEAD was not executed |
| G13 Generators | **PASS** | Rust `starter:make-resource` generated a tenant table with `protect_postgres`, migration and 2 tests; Go generators from the previous evidence |
| G14 Skills | **PASS** | Tenancy skills and RLS documentation updated to real files/APIs; external model evaluations were **NOT RUN** |
| G15 Journal | **BLOCKED** | Invalidation, output loss, write failure, lock and command-timeout tests green; real disk-full, network interruption and cancellation were **NOT RUN** |
| G16 Runner | **BLOCKED** | Linux readiness timeout kills the process group and exits non-zero; per-OS browser opening (Windows/macOS) was **NOT RUN** |
| G17 Distribution | **PASS** | Valid signed bundle updated a test binary; tampered, unsigned, wrong-signer, bad-hash and no-anchor bundles refused; SBOM and provenance configured; no public release published |
| G18 Platform | **BLOCKED** | No release installs on clean Windows/macOS; CI portable only runs CLI commands |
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

Executed 2026-12-06: PostgreSQL 17.12 and MySQL 8.0.33 locally; previous CI runs
`47597016872` (14 jobs), `47601555796` (MySQL matrix) and `47602032548`. This HEAD
was not pushed, so it has no CI run of its own.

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

## 6. Blockers and residual risks

1. **Clean-environment installer**: both toolchains exist on this host and Docker
   is unavailable. The real missing-toolchain installation (download, checksum,
   extraction, PATH persistence, resume) remains unexecuted. G03/G04 stay BLOCKED.
2. **Docker provisioner**: the local daemon is down; CI uses service containers.
   The real container path and the `Docker` flag selection in `performInstall`
   remain open.
3. **Platform installs**: Windows/macOS release installs were not executed; the
   CI portable job only runs CLI/catalog commands. G18 stays BLOCKED.
4. **Visual fidelity**: no fresh desktop/tablet/mobile light/dark comparison for
   this HEAD. G12 stays BLOCKED.
5. **Journal failure matrix**: disk-full, network interruption and cancellation
   were not simulated; only write failure, locks, invalidation and timeouts. G15
   stays BLOCKED.
6. **Spatie breadth**: only Health was newly adopted. Activitylog, Media Library
   and Query Builder are compatible but duplicate native contracts; backup, PDF
   and the remaining packages have no demonstrated product need yet.
7. **Release channel**: no public release was published (authorization required).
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

The 24 data combinations, both RLS implementations, the tenancy preflight, the
signed update path, the journal/runner safety fixes and the Spatie Health
integration have executed evidence. The gates that require a clean host, a real
Docker daemon, Windows/macOS release installs, the visual comparison and the full
failure matrix are **BLOCKED** or **NOT RUN**. Therefore:

**v1.0 pendiente de aceptación.** Do not publish a v1.0 tag until G03, G04, G05,
G12, G15, G16 and G18 have executed evidence or the owner approves a reduced
scope in writing.
