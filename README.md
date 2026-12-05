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
  --yes

cd inventory
../lps setup --target .
```

Create the first administrator with unique credentials:

```sh
export STARTER_ADMIN_NAME="Admin"
export STARTER_ADMIN_EMAIL="admin@example.com"
export STARTER_ADMIN_PASSWORD="a-long-unique-password"
../lps setup --target . --skip-install --skip-build
```

Build and start:

```sh
npm run build
./lps dev --target .
```

`lps dev` starts the backend, queue worker and Vite, waits for `/up`, then opens the browser. It never opens the browser before the application answers. Run `lps setup` first (or `npm ci` in the generated project); without frontend dependencies `lps dev` now stops with an actionable message instead of `concurrently: command not found`.

## Commands

| Command | Purpose |
| --- | --- |
| `lps` | Inline TUI wizard (Huh v2) when a terminal is attached. |
| `lps new [name]` | Validate, plan and compose an application. Supports `--dry-run`, `--json`, `--yes`, `--target`, `--allow-unverified`. |
| `lps doctor [--target .] [--fix] [--deep]` | Inspect toolchains, database reachability, app files and ports. |
| `lps setup [--target .]` | Install dependencies, migrate, seed the administrator when `STARTER_ADMIN_*` is set, build, and offer to start the app. |
| `lps verify [--target .] [--fast]` | Run the backend and frontend checks of a generated app. |
| `lps dev [--target .] [--port 8000]` | Start a generated app, wait for `/up`, and open it when ready. |
| `lps templates list` | List built-in templates. |
| `lps capabilities list [--backend go\|rust]` | List capabilities, profiles and compatibility rows. |
| `lps capabilities add <capability>... --target .` | Upgrade a generated Studio Admin app to the profile that provides the capability, with a reviewable plan. |
| `lps profiles list` | List functional profiles and their capabilities. |
| `lps versions` | Show the creator, framework and toolchain versions. |
| `lps update` | Check the pinned versions against published upstream tags. |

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

The command reads `starter.json`, resolves the smallest Studio Admin profile that provides the requested capabilities, and plans the `.env`, `Cargo.toml` feature and forward-migration changes. It refuses Clean apps, unknown capabilities and backend-incompatible requests, and it never rewrites domain code. A plan is preflighted against the file contents it read; a concurrent edit aborts before writing. `--json` and `--non-interactive` do not prompt; `--dry-run` writes nothing. The Go upgrade is configuration-only because the Studio tree installs every migration; the Rust tenancy upgrade adds `0006_..._add_tenancy_tables.rs` because the original organization migration ran as a no-op before the feature existed. Enabling tenancy on an app that already holds rows installs the schema but does not assign those rows to an organization; the plan warns and the operator must review ownership and isolation before using multi-tenant scoping.

## Supported matrix

| Backend | Template | Profiles | SQLite | PostgreSQL | MySQL |
| --- | --- | --- | --- | --- | --- |
| Laravel Go 0.2.0 | Clean | clean | verified | unverified | unverified |
| Laravel Go 0.2.0 | Studio Admin | admin | **verified** | unverified | unsupported |
| Laravel Go 0.2.0 | Studio Admin | saas | **verified** | unverified | unsupported |
| Laravel Go 0.2.0 | Studio Admin | enterprise | **verified** | unverified | unsupported |
| Laravel Rust 0.1.4 | Clean | clean | verified | unverified | unverified |
| Laravel Rust 0.1.4 | Studio Admin | admin, saas, enterprise | **verified** | unverified | unverified |

The matrix is enforced by `catalog/compatibility.yaml`. A combination marked `unverified` requires `--allow-unverified` and prints a warning; `in-progress` and `unsupported` are refused. No combination is declared supported because a URL changed.

### What Studio Admin includes

- Session login/logout, account profile, password change, other-session revocation.
- Organizations, memberships, invitations and shared-database tenancy (SaaS profile).
- Approvals, queued CSV exports and signed inbound webhooks with replay protection (Enterprise profile).
- Users: search, status filter, create, edit, suspend.
- Roles and permissions with server-side enforcement.
- Audit log with filters, resource history and CSV export.
- Notifications with read state and email preferences.
- Private document upload, authorized download and delete (PDF, PNG, JPEG, WebP, 8 MB).
- Per-user locale, theme and timezone.
- API credentials with hashed storage and revocation.
- Light/dark themes, command palette, responsive navigation, empty/loading/error states.

The Rust Studio Admin additionally ships outgoing webhook retries and its native resource generator. The Go template ships approvals, exports and signed inbound webhooks for the Enterprise profile.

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
| Laravel Rust | 0.1.4 | Pinned `laravel-rust = "=0.1.4"` and `Cargo.lock`; official skeleton 0.2.0 is recorded for the next upgrade |
| Laravel CLI | 0.5.0 | `laravel --version` |
| Inertia React / Vite / server | 3.8.0 / 3.8.0 / 0.1.1 | Studio lockfiles |
| React / TypeScript / Vite Plus | 19.3.0 / 5.9.3 / 1.8.0 | Studio lockfiles |
| Node | 22.18+, 24.11+ or 26+ | Official skeletons and Studio package engines |

## Security

- No default administrator password. `STARTER_ADMIN_*` is required and the password must be at least 16 bytes.
- `.env` is written with mode `0600`; `APP_KEY` is random per project.
- Authorization is enforced in the backend (`starter.Require`), not by hiding menus.
- Private documents are served through an authorized handler; foreign rows return 404.
- Audit records actions, actor and resource; secrets and file contents are excluded.
- The creator refuses an existing target and never deletes user files.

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

- **Outgoing webhook retries** are implemented through the queue; the Go test suite covers signing and tenant scoping, while a long-running retry schedule is a production-queue behavior.
- **MySQL** is implemented in Laravel but no MySQL server was available for the homologation run; it is `unverified`.
- **macOS and Windows** binaries are not claimed as verified by this environment. The CI matrix is the place to prove them.
- **Rust** remains on 0.1.4 while the official skeleton is 0.2.0. The next upgrade needs a separate migration and rerun.
- **Spatie Permission Go and Rust** are adopted for RBAC. Rust uses the package schema (`roles`, `permissions`, teams), its migration, registrar and tests; the old custom `access_*` tables were removed. Activitylog/Media Library and the rest remain audited but not adopted. See `docs/research/spatie-package-audit.md`.
- **Studio visual screenshots** are only recorded when a real browser runs; otherwise the report says they did not run.
- **Native generators**: Go has `starter:make-page`, `starter:make-resource`, `starter:make-module` and `starter:make-dashboard`. The Rust template keeps its Python generator.
- **Organization role editing** in the Go SaaS UI is not exposed; membership roles are owner/admin/member and are enforced server-side. The Rust template keeps its full tenant role editor.

## License

MIT. See `LICENSE` and the per-template notices under `licenses/` and `docs/research/upstream-provenance.md`.
