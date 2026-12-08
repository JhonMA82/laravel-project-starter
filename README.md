# Laravel Project Starter

*From domain to production.*

`lps` creates standalone **Laravel Go** and **Laravel Rust** applications with a real administrative foundation, Studio Admin, agent skills and reproducible verification.

The creator is a single Go executable. It never requires Python, PHP, Composer or Node to compose a project; Node is only needed to build the generated frontend.

## Quick start

```sh
go build -o lps ./cmd/lps

./lps new inventory \
  --backend go \
  --template studio-admin \
  --profile admin \
  --database sqlite \
  --yes --no-start
```

`lps new` now runs the complete installation: dependencies, database provisioning,
migrations, the first administrator, frontend and backend builds, and the generated
tests. It ends with an offer to start and open the application; `--no-start` only
skips that question. For the Admin profiles the administrator is prompted with a
hidden password, or supplied through `STARTER_ADMIN_NAME`, `STARTER_ADMIN_EMAIL` and
`STARTER_ADMIN_PASSWORD` in non-interactive mode.

`--compose-only` keeps the old file-only behavior for CI or advanced workflows and
prints that it is not a complete installation. `lps setup` remains the idempotent
recovery path and reruns only the stages not already recorded in `.lps/install.json`. A stage reruns when its lockfiles, migrations, source trees, logical database or outputs change; the journal is written atomically, save failures fail the run, and a per-project lock prevents concurrent installs.

Start the application:

```sh
./lps dev --target inventory
```

`lps dev` starts the backend, queue worker and Vite, waits for `/up`, then opens the browser. It never opens the browser before the application answers. If the health check does not answer before `--timeout`, it stops the process group and exits non-zero. If you used `--compose-only`, run `lps setup` first (or `npm ci`). Without frontend dependencies `lps dev` stops with an actionable message instead of `concurrently: command not found`.

## Commands

| Command | Purpose |
| --- | --- |
| `lps` | Inline TUI wizard (Huh v2) when a terminal is attached. |
| `lps new [name]` | Validate, compose and install an application. Supports `--dry-run`, `--json`, `--yes`, `--target`, `--allow-unverified`, `--compose-only`, `--skip-install`, `--skip-migrate`, `--skip-build`, `--skip-verify`, `--no-start`. |
| `lps doctor [--target .] [--backend go\|rust] [--fix] [--dry-run]` | Inspect only the selected backend, install missing user-space toolchains after consent, and re-check. |
| `lps setup [--target .]` | Idempotent recovery: rerun only the stages not recorded, then offer to start. |
| `lps verify [--target .] [--fast]` | Run the backend and frontend checks of a generated app. |
| `lps dev [--target .] [--port 8000] [--timeout 90s]` | Start a generated app, wait for `/up`, open it when ready, and stop the process group with a non-zero exit on timeout. |
| `lps templates list` | List built-in templates. |
| `lps capabilities list [--backend go\|rust]` | List capabilities, profiles and compatibility rows. |
| `lps capabilities add <capability>... --target .` | Upgrade a generated Studio Admin app to the profile that provides the capability, with a reviewable plan. |
| `lps profiles list` | List functional profiles and their capabilities. |
| `lps versions` | Show the creator, framework and toolchain versions. |
| `lps update [--check] [--yes] [--dry-run]` | Verify and install a signed lps release over the current binary; never touches generated apps. |

Every command accepts `--json` and returns a stable envelope:

```json
{ "status": "ok", "command": "lps new", "result": { } }
```

Exit codes: `0` success, `1` failure, `2` usage, `3` unsupported combination, `4` verification failure.

### Interactive TUI

`lps` and `lps new` open an inline Huh v2 form when stdin is a terminal and required decisions are missing. It keeps the shell context, preselects `Laravel Go`, `Studio Admin`, `SQLite` and `Admin`, filters template/profile options by the current selection, and reviews the plan before writing. Keys: arrows or `j`/`k`, `/` filter, `Enter` advance/confirm, `Shift+Tab` back, `Esc` clears a filter and `Ctrl+C` cancels. Inline rendering adapts to the terminal width; below `50x12` it prints `terminal too small: need 50x12`. `LPS_ACCESSIBLE=1` forces Huh's line-by-line mode, `LPS_THEME=light|dark` pins the theme, and `NO_COLOR` selects the monochrome theme. `--yes`, `--json`, `--non-interactive` and `LPS_NO_INTERACTIVE` never open it.

### Adding a capability to an existing application

```sh
lps capabilities add tenancy --target inventory --dry-run
lps capabilities add tenancy --target inventory --yes
```

The command reads `starter.json`, resolves the smallest Studio Admin profile that provides the requested capabilities, and plans the `.env`, `Cargo.toml` feature and forward-migration changes. It refuses Clean apps, unknown capabilities and backend-incompatible requests, and it never rewrites domain code. A plan is preflighted against the file contents it read; a concurrent edit aborts before writing. `--json` and `--non-interactive` do not prompt; `--dry-run` writes nothing. The Go upgrade is configuration-only because the Studio tree installs every migration; the Rust tenancy upgrade adds `0006_..._add_tenancy_tables.rs` because the original organization migration ran as a no-op before the feature existed. Enabling tenancy runs a fail-closed preflight against the application database: it counts rows whose `organization_id` or `scope_id` is still 0 and refuses to plan the upgrade when any exist, listing the tables. The operator assigns ownership with a reviewed forward data migration (and moves Rust files under `scopes/0`), then reruns the command. See [tenancy activation](docs/upgrades/tenancy-activation.md).

## Supported matrix

| Backend | Template | Profiles | SQLite | PostgreSQL | MySQL |
| --- | --- | --- | --- | --- | --- |
| Laravel Go 0.2.0 | Clean | clean | verified | **verified** | **verified** |
| Laravel Go 0.2.0 | Studio Admin | admin | **verified** | **verified** | **verified** |
| Laravel Go 0.2.0 | Studio Admin | saas | **verified** | **verified** | **verified** |
| Laravel Go 0.2.0 | Studio Admin | enterprise | **verified** | **verified** | **verified** |
| Laravel Rust 0.2.0 | Clean | clean | verified | **verified** | **verified** |
| Laravel Rust 0.2.0 | Studio Admin | admin, saas | **verified** | **verified** | **verified** |
| Laravel Rust 0.2.0 | Studio Admin | enterprise | **verified** | **verified** | **verified** |

The matrix is enforced by `catalog/compatibility.yaml` and mirrors it. A combination marked `unverified` requires `--allow-unverified` and prints a warning; `unsupported` is refused. No combination is declared supported because a URL changed.

### What Studio Admin includes

- Session login/logout, configurable registration (`STARTER_REGISTRATION`), email verification, password reset, account profile, password change and other-session revocation.
- Organizations, memberships, invitations and shared-database tenancy (SaaS profile).
- Approvals, queued CSV exports and signed inbound webhooks with replay protection (Enterprise profile).
- Users: search, status filter, create, edit, suspend.
- Roles and permissions with server-side enforcement.
- Audit log with filters, resource history and CSV export.
- Notifications with read state and email preferences.
- Private document upload, authorized download and delete (PDF, PNG, JPEG, WebP, 8 MB).
- Per-user locale, theme and timezone.
- API credentials with hashed storage, revocation, a bearer-authenticated `/api/v1` (identity and documents), rate limits and an OpenAPI contract in `docs/api/openapi.yaml`.
- Light/dark themes, command palette, responsive navigation, empty/loading/error states.
- Health checks (database, cache, disk) at `/health` and authorized `/health/results`, protected by a per-project `HEALTH_SECRET_TOKEN`.

The Go Studio Enterprise template adds queued outgoing webhook delivery with retries; the Rust Studio Enterprise template ships signed inbound webhooks and its native resource generator. Rust outgoing delivery is an owner decision pending, not a silent capability claim.

## Architecture

```mermaid
flowchart LR
  CLI[lps CLI] --> CAT[Catalog resolver]
  CAT --> COMP[Composer]
  COMP --> ASSETS[Embedded templates]
  COMP --> PATCH[Typed patches]
  COMP --> MAN[starter.json]
  CLI --> ENV[Doctor / setup]
  CLI --> VER[Verify]
  CLI --> DEV[Dev runner]
  ASSETS --> GO[Go clean / Studio]
  ASSETS --> RS[Rust clean / Studio]
```

- **Catalog** — `catalog/*.yaml`: frameworks, databases, templates, profiles, capabilities, compatibility. Embedded in the binary.
- **Composer** — resolves a request into files, typed patches, env and a manifest; writes to a temporary directory and publishes atomically. It refuses an existing target.
- **Templates** — `templates/_go/*` and `templates/rust/*`. Full, version-pinned trees; no network at composition time.
- **Environment** — detects official toolchains and reports actionable fixes. `setup` uses the official package managers.
- **Verification** — runs the chosen app's real checks; a check that did not execute is reported as not run.

Generated projects carry `starter.json` (versions, profile, capabilities, managed file hashes, provenance) and `AGENTS.md` with the commands and skills that match the installed code. They never import the creator at runtime.

## Repository layout

```text
cmd/lps/                  CLI entry point
internal/                 catalog, compose, doctor, CLI
catalog/                  versioned catalog and compatibility rules
templates/_go/            Go clean and Studio Admin
templates/rust/           Rust clean and Studio Admin
profiles/examples/        optional Studio gallery overlay
docs/research/            upstream audit, provenance, compatibility
tests/                    creator tests
```

## Upstream versions

| Component | Version | Evidence |
| --- | --- | --- |
| Laravel Go | 0.2.0 | Official skeleton generated with Laravel CLI 0.5.0; `go.laravel.com v0.2.0` |
| Laravel Rust | 0.2.0 | Pinned `laravel-rust = "=0.2.0"` and `Cargo.lock`; both templates compile and lint on the official 0.2 skeleton |
| Laravel CLI | 0.5.0 | `laravel --version` |
| Inertia React / Vite / server | 3.8.0 / 3.8.0 / 0.1.1 | Studio lockfiles |
| React / TypeScript / Vite Plus | 19.3.0 / 5.9.3 / 1.8.0 | Studio lockfiles |
| Node | 22.18+, 24.11+ or 26+ | Official skeletons and Studio package engines |

## Security

- No default administrator password. `STARTER_ADMIN_*` is required and the password must be at least 16 bytes.
- `.env` is written with mode `0600`; `APP_KEY` is random per project. `.env.example` only documents placeholders. Database credentials are unique per project; plans and JSON envelopes never contain their values.
- Authorization is enforced in the backend (`starter.Require`), not by hiding menus.
- Private documents are served through an authorized handler; foreign rows return 404.
- Audit records actions, actor and resource; secrets and file contents are excluded.
- The creator refuses an existing target and never deletes user files. Rotation guidance: [docs/security/secrets.md](docs/security/secrets.md).

## Verification

```sh
go build ./...
go test ./...
./lps new demo --backend go --template studio-admin --profile admin --database sqlite --target /tmp/demo --yes
./lps setup --target /tmp/demo
./lps verify --target /tmp/demo
```

The generated-app checks run in a directory outside this repository. See `docs/verification/` for the recorded results and `docs/research/compatibility-matrix.md` for the evidence per combination.

## Known limitations

These are verified gaps, not promises:

- **Outgoing webhook retries** are implemented through the queue in Go; the Go test suite covers signing and tenant scoping, while a long-running retry schedule is a production-queue behavior. Rust implements signed inbound webhooks; outgoing endpoint/delivery remains an owner decision (`catalog/capabilities.yaml` marks `webhooks` as `partial`).
- **MySQL and PostgreSQL** are verified across all 24 backend/profile/database combinations (PostgreSQL 17.12 and MySQL 8.0.33 locally, plus CI). PostgreSQL RLS protects both backends: Go covers documents, notifications, approvals, exports and the webhook tables; Rust covers every `scope_id` table through migration `0008`, the request middleware and the API/webhook transaction seam. API tokens stay application-scoped in both because auth resolves them before the organization is known. For PostgreSQL, `lps setup` and `lps verify` run a `secure` gate with the exact runtime DSN: the application role must not be a superuser, have `BYPASSRLS`/`CREATEROLE`, own a protected table or lack DML; migrations use a separate migrator identity in `.lps/migrate.env`. Docker is optional when an external PostgreSQL/MySQL server exists; an explicit `LPS_DATABASE_URL` never falls back to a local container.
- **macOS and Windows** binaries are not claimed as verified by this environment. The CI matrix is the place to prove them.
- **Rust** uses the official 0.2.0 framework and skeleton; the upgrade was recompiled, linted and tested for both templates.
- **Spatie Permission Go and Rust** are adopted for RBAC. Rust uses the package schema (`roles`, `permissions`, teams), its migration, registrar and tests; the old custom `access_*` tables were removed. Activitylog/Media Library and the rest remain audited but not adopted. See `docs/research/spatie-package-audit.md`.
- **Studio visual screenshots** are only recorded when a real browser runs; otherwise the report says they did not run.
- **Native generators**: both backends ship `starter:make-page`, `starter:make-resource`, `starter:make-module` and `starter:make-dashboard`; the Rust generator runs inside the app with Cargo and needs no Python, Go or starter checkout.
- **Organization role editing** in the Go SaaS UI is not exposed; membership roles are owner/admin/member and are enforced server-side. The Rust template keeps its full tenant role editor.

## Architecture notes

- [Shared Studio Admin frontend](docs/architecture/shared-frontend.md): canonical React source plus backend overlays, composed deterministically.

## License

MIT. See `LICENSE` and the per-template notices under `licenses/` and `docs/research/upstream-provenance.md`.

## Signed releases

Official release builds embed an Ed25519 public key. `lps update` verifies
`checksums.txt.sig` over the release checksums with that anchor before it trusts
the archive hash, and refuses unsigned releases, unknown keys, downgrades and
missing trust anchors. Key generation, rotation and the test bundle are in
[docs/security/release-signing.md](docs/security/release-signing.md).
