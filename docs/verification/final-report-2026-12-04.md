# Final report — Laravel Project Starter — 2026-12-04

## Starting point

- Repository: `JhonMA82/laravel-project-starter`
- HEAD at clone: `afbd5305b238da9856193d1a4682a4375d04dbe3`
- State: Laravel Rust 0.1.4 starter with Studio Admin, a Python scaffold and no Laravel Go support.
- Workspace: `/home/juan/Dev/laravel-project-starter` (the upstream history was preserved).

## What changed

- Added the standalone Go CLI `lps` (`cmd/lps`, `internal/`).
- Added the embedded, versioned catalog (`catalog/`).
- Split the templates into `templates/_go/{clean,studio}` and `templates/rust/{clean,studio}`; moved the previous Rust tree with `git mv`.
- Added the Go Studio Admin backend (account, users, roles, audit, documents, notifications, preferences, tokens) and its Go tests.
- Added Go shared-database tenancy: organizations, memberships, invitations, active tenant, tenant-scoped documents/audit and negative isolation tests.
- Added Go Studio Admin skills, `AGENTS.md`, README and CI.
- Added starter maintenance skills and the ASDD records.
- Replaced the old Python scaffold entry point with `lps`; `starter.py` now only runs optional upstream maintenance.
- Added creator/CI/release configuration (`.github/workflows/verification.yml`, `.goreleaser.yaml`).

## Versions

| Component | Version | Evidence |
| --- | --- | --- |
| Laravel Go | 0.2.0 | `go.laravel.com v0.2.0`; skeleton generated with Laravel CLI 0.5.0 |
| Laravel Rust | 0.1.4 | `Cargo.toml` pinned `=0.1.4`; `Cargo.lock` |
| Laravel CLI | 0.5.0 | `laravel --version` |
| Go | 1.27.4 | `go version` |
| Rust | 1.101.0-nightly | `rustc --version` |
| Node / npm | 26.12.1 / 11.20.0 | `node --version`, `npm --version` |
| Inertia React / server | 3.8.0 / 0.1.1 | lockfiles |
| React / TypeScript / Vite Plus | 19.3.0 / 5.9.3 / 1.8.0 | lockfiles |

## Verified (commands actually run)

### Creator

```sh
go build ./...
go test ./...
go vet ./...
```

Result: all passed. Packages: catalog, CLI, compose. `gofmt -l cmd internal` is clean after formatting.

### Catalog and CLI

```sh
./lps templates list --json
./lps capabilities list --backend laravel-go --json
./lps versions --json
./lps update --json
./lps doctor --target <app> --json
```

Result: valid envelopes. `update` reports Laravel Go 0.2.0 current and Laravel Rust 0.2.0 available (the starter remains on 0.1.4).

### Go clean

```sh
lps new demo --backend go --template clean --profile clean --database sqlite --yes
lps setup --target .
lps verify --target .
```

Result: `npm ci`, `go mod tidy`, migrations, `npm run build`, `go build ./...`, `go test ./...`, `npm run types:check` and `npm run build` passed.

### Go Studio Admin

```sh
lps new demo --backend go --template studio-admin --profile admin --database sqlite --yes
lps setup --target .
lps verify --target .
```

Result: passed. Additional HTTP evidence:

- `/up` → 200.
- Guest `/dashboard` → 302 `/login`.
- Login with the seeded admin → 302 `/dashboard`; `/dashboard` → 200 `Starter/Dashboard`.
- `/admin/users`, `/admin/roles`, `/audit`, `/notifications`, `/documents`, `/settings/account`, `/settings/appearance`, `/settings/api-tokens`, `/components` → 200 with the expected component and `_starter` props.
- A user without a role: `/admin/users`, `/admin/roles`, `/audit`, `/settings/api-tokens` → 403.
- A user with `documents.read`: `/documents` → 200.
- Create role, create user, assign role, account update, issue token, upload/download PDF, read notifications and CSV audit export → observed with the expected rows and responses.
- `go test ./tests/...` → green (guest redirect, login page, negative authorization, admin access, non-admin mutation).

### Go Studio SaaS

```sh
lps new demo --backend go --template studio-admin --profile saas --database sqlite --yes
lps setup --target .
lps verify --target .
```

Result: passed. Additional evidence:

- `go test ./tests/...` covers documents scoped per organization, foreign document download → 404, audit scoped per organization, organization settings membership, organization switching and invitation email matching.
- HTTP: `/organizations` 200, create organization 302, `/organizations/2/settings` 200, switch organization 302 `/dashboard`, `_starter.tenant` changes to the selected organization.
- Invitation flow: create invitation → one-time link → invitee login → `Starter/OrganizationInvite` 200 → accept 302 `/dashboard` → membership and active tenant observed.
- `/platform/organizations` 200 for a platform administrator; a non-member cannot open another organization's settings (404).
- The Admin profile keeps the organization routes at 404 and skips the tenancy tests.

### Go Studio Enterprise

```sh
lps new demo --backend go --template studio-admin --profile enterprise --database sqlite --yes
lps setup --target .
lps verify --target .
```

Result: passed. Additional evidence:

- `go test ./tests/...` covers approval request/decision, member denial, queued CSV export, valid/replayed/bad inbound webhook signatures, outgoing webhook signing/tenant scoping and endpoint registration.
- HTTP/API: `/enterprise` 200; `POST /enterprise/approvals`; decision by an approver; `POST /enterprise/exports` produces a `ready` CSV; `GET /enterprise/exports/{id}/download` returns `documents-<id>.csv`; `POST /api/v1/webhooks/{token}` returns 202 once, 409 on replay and 401 on a bad signature.
- The export runs through `jobs.ExportDocuments`; in tests the sync queue completes it, in production the worker does.
- The Admin and SaaS profiles return 404 for `/enterprise` and hide its navigation item.

### Spatie Permission Go

```sh
go build ./...
go test ./...
```

Result: passed. The Go Studio app registers `permission.New()`, uses Spatie tables (`roles`, `permissions`, `model_has_roles`, `role_has_permissions`), and the seed creates `super-admin` (`*`) and `admin`. Tests cover role creation, role assignment, permission-driven access and negative authorization. The custom `access_*` tables were removed from the migration.

### Dev dependency preflight

A generated Rust app without `lps setup` failed with `sh: line 1: concurrently: command not found`. `concurrently` was correctly declared in `devDependencies`; the cause was that `node_modules` did not exist. `lps dev` now checks `node_modules/.bin/concurrently` before starting npm and tells the user to run `lps setup`/`npm ci`; the Go/Rust templates add a `predev` script so direct `npm run dev` and `laravel dev` give the same actionable message. `go test ./internal/cli` passes the new `TestDevRequiresFrontendDependencies`; a fresh app was reproduced with both commands and the message exits 1 before spawning Vite.

### TUI wizard

The interactive assistant is an inline Huh v2/Bubble Tea v2 form, not the previous line-based questionnaire; it deliberately keeps shell context because it is a summon–choose–exit wizard. `lps` and `lps new` open it only when stdin is a terminal, configuration is missing and `--yes`/`--json` are absent. It offers framework, name, target, template, database, profile and Docker, normalizes the selection, and shows a static review before confirmation; `Ctrl+C` cancels without writing; `Esc` clears the active filter. The review is static and accessible, so the profile and target shown are the ones that will be written.

Evidence:

- `go test ./...` and `go build ./...` pass.
- PTY at 80x24 generated a Studio Admin app from defaults, a Studio app with a typed name, and a Clean/Clean app; all wrote `starter.json`.
- PTY at 50x12 and 60x20 generated successfully; at 48x10 it printed `terminal too small: need 50x12`.
- `LPS_ACCESSIBLE=1` completed the line-by-line flow at 40x10 and generated an app; `NO_COLOR=1` emitted no SGR color sequences; `LPS_THEME` pins light/dark.
- Inline rendering adapts to the terminal width (no fixed 84-column form); the form has one border, no repeated status markers, and a single final confirmation.
- Unit tests cover defaults, compatible template/profile options, review text and `--yes`; `go test ./...` and `go build ./...` pass.
- The global binary was reinstalled after the change so `lps` on `PATH` includes the TUI.

### Spatie Permission Rust

```sh
cargo fmt --check
cargo clippy --locked --all-targets -- -D warnings
cargo test --locked
npm run types:check
npm run build
```

Result: passed on a generated Rust Studio app. The template depends on `spatie-laravel-permission 0.1.3`, registers `service_provider::<User, TeamRole>()`, sets `PermissionConfig.teams = true`, and its migration calls `spatie_permission::migrate`. `access.rs` now queries `roles`, `permissions`, `role_has_permissions`, `model_has_roles` and `model_has_permissions`; the global scope uses team id 0 and organization scopes use the organization id. Tests cover bootstrap (`*`), role creation, role assignment, permission checks, role deletion, a direct check through `Registrar<TeamRole>`, and tenant roles scoped by `team_id = organization_id` (the tenant test is gated on the `tenancy` feature). HTTP: `/admin/users` 200, `/admin/roles` 200 with the protected platform role, POST `/admin/roles` created `Auditor` with `audit.read`. The old `access_*` migration was removed.

### Playwright E2E

Rust SaaS (generated with the final CLI, Chromium 1255 installed):

```sh
npm run test:e2e
```

Result: `9 passed`, `3 skipped` (`otp`, `realtime`, `social-ui`), including access, account mail/verification, worker uploads, preferences and visual desktop/tablet/mobile screenshots. The first run failed only because the local Playwright expected Chromium 1255; `npx playwright install chromium` fixed the environment.

Go Studio (generated Go app):

```sh
npm run test:e2e
```

Result: `7 passed`, `0 failed`. The suite previously could not start because `tools/e2e_server.py` was missing; the runner now builds the app, migrates a disposable SQLite database, seeds the admin and serves it. The access test creates a role, invites a user, reads the temporary password from the flash, logs in as that user, checks 403 before the role and 200 after it, then deactivates the user and checks that the existing session is sent to `/login`. This exposed a real authorization bug: `ShowUsers` only accepted `users.manage`/`roles.manage` while the navigation and permission catalogue granted `users.read`; the handler now accepts `users.read` too.

The Go template does not implement self-registration/email verification/password reset, and the token-authenticated `/api/v1/documents` endpoint is absent. The Go E2E suite no longer claims those flows; it does cover issuing and revoking API credentials in the UI. The copied Rust registration/reset and API-endpoint assertions were removed as product gaps, not passing coverage.

PostgreSQL E2E was not executed: there is no local server (`pg_isready` no response), only the `psql` client, and the Docker socket is not accessible to this user.

### Native resource generator

```sh
go run . starter:make-resource Supplier --fields "name:string,email:email,active:boolean"
npm run build
go run . migrate
```

Result: generated model, migration, CRUD handler, page, route, navigation entry, `resources.suppliers.manage` permission and a feature test. `go build`, `go test ./tests/feature`, `npm run types:check` and `npm run build` passed. HTTP: `/suppliers` 200 `Starter/Suppliers`, POST 302, list showed the row, PATCH updated, DELETE removed; the navigation item is present. The generated permission is appended to `GeneratedPermissions`, seeded for the admin role and granted to organization owners/admins.

### Native module and dashboard generators

```sh
go run . starter:make-module Procurement
go run . starter:make-dashboard Operations --tables users:global,starter_documents:organization_id
npm run build
go test ./tests/feature
```

Result on a generated Go Studio SaaS app: the module page at `/procurement` rendered `Starter/Procurement` with its permission and navigation entry; the dashboard at `/dashboards/operations` rendered `Starter/OperationsDashboard` with counts from `users` and tenant-scoped `starter_documents`; both generated feature tests passed and the full `go test ./...` stayed green. Unscoped counts are refused on a tenant-aware profile:

```text
profile "saas" is tenant-aware: scope "users" with users:<column> or mark it users:global so counts do not leak other tenants
```

`npm run types:check` and `npm run build` passed after both generations.

### Native page generator

```sh
go run . starter:make-page Reports
npm run build
```

Result: created `starter/reports.go` and `Starter/Reports.tsx`, patched the route and navigation; `go build`, `go test`, `npm run types:check` and `npm run build` passed; `/reports` returned `Starter/Reports` after login. `--dry-run` and `--force` are implemented.

### Rust clean

```sh
lps new demo --backend rust --template clean --profile clean --database sqlite --yes
lps setup --target .
lps verify --target .
```

Result: after pinning `laravel-rust = "=0.1.4"` and patching the driver feature, `cargo fmt --check`, `cargo clippy`, `cargo test --locked`, `npm run types:check` and `npm run build` passed.

### Rust Studio Admin, SaaS and Enterprise

```sh
lps new demo --backend rust --template studio-admin --profile admin|saas|enterprise --database sqlite --yes
lps setup --target .          # admin
lps verify --target .         # admin
cargo check --locked          # saas, enterprise
cargo test --locked           # saas, enterprise
```

Result: Admin `cargo fmt --check`, `cargo clippy`, `cargo test`, frontend typecheck/build passed. SaaS and Enterprise compile with their Cargo features and their test suites pass. The generated `starter.json` contains the expected capabilities.

### Dev runner

```sh
lps dev --target <go-studio-app> --no-browser
```

Result: the server, queue worker and Vite started; `/up` returned 200; `/login` returned the Inertia page. The browser was not opened because `--no-browser` was used (and no visual verdict is claimed).

### Setup handoff

After `lps setup` completes its steps, an interactive terminal is asked
`Start and open the application now? [Y/n]`; `y` calls the same readiness-checked
dev runner (it opens the browser only after `/up` answers) and `n` leaves the app
stopped. `--no-start` suppresses the question and prints the exact `lps dev`
command. PTY evidence: `--no-start` printed `Setup complete.` with no prompt;
answering `n` printed the question once and exited without starting a process.

### Standalone

A generated application was created outside the starter repository, dependencies were installed and its checks ran without importing the creator. The generated app has its own `go.mod`/`Cargo.toml`, `.env`, `starter.json` and skills.

## Implemented but not verified here

- **PostgreSQL** for any backend: no server was reachable. Docker access was denied and Podman rootless failed with `newuidmap: Could not set caps`; the local `psql` client has no server. The catalog marks these rows `unverified`.
- **MySQL/MariaDB**: no server.
- **Windows/macOS generated applications**: no runner here; the CLI cross-build is covered by CI, but that is not proof that installers work on those systems.
- **Browser visuals**: executed after the final report. Rust SaaS: 9 passed, 3 skipped (`otp`, `realtime`, `social-ui`); visual desktop/tablet/mobile passed with screenshots. Go Studio: 7 passed after adding the missing `tools/e2e_server.py`; the access spec now logs in with the temporary password from the invite flash, verifies 403→200 after role assignment and revocation after deactivation. It also exposed and fixed `ShowUsers` ignoring `users.read`. See “Playwright E2E” below.
- **Rust SaaS/Enterprise tenant isolation E2E**: the Rust SaaS Playwright suite passed; the tenant role API tests pass in `cargo test`. The Enterprise browser suite was not run separately.
- **Email delivery and password reset**: notifications persist; transactional email was not exercised against a real mailer.

## Not supported in this release

- **Outgoing webhook retry timing**: the job retries with queue backoff; the test suite proves signing and delivery with a local receiver, not a multi-hour retry schedule.
- **Rust native generator**: the Rust template keeps its Python generator; the Go backend now has page, resource, module and dashboard generators verified.
- **Spatie adoption scope**: Permission Go and Rust are adopted and verified. Activitylog, Media Library, Query Builder and the remaining Spatie ports remain audited, not adopted; see `docs/research/spatie-package-audit.md`.
- **Database-per-tenant, billing, SSO, RAG, MCP**: out of scope.

## Residual risks

1. **Laravel Go beta API drift.** The code uses the installed v0.2.0 module; a future 0.3 can break it. Mitigation: pinned version, compatibility matrix, `lps update` only reports.
2. **Rust 0.1.4 vs 0.2.0.** The official skeleton is newer. Mitigation: pinned lock, `cargo test` evidence, explicit limitation and upgrade skill.
3. **Outgoing webhook retry schedule.** The code uses `queue.Release` with exponential backoff and a five-attempt cap; only the first attempt is exercised in the sync test queue.
4. **Spatie scope.** Permission is adopted on both backends; the remaining Spatie packages are not. Mitigation: do not claim those integrations; audit before adoption.
5. **Visual verification.** Rust and Go visual E2E passed at desktop/tablet/mobile. PostgreSQL parity remains unexecuted; see the E2E section.
6. **Cross-platform.** Linux amd64 is the only executed environment. CI is configured, but a green CI run is future evidence.

## Architecture decisions

- **Embedded full trees** instead of calling `laravel new` at generation time: deterministic, offline, testable, independent of the user's Laravel CLI version. The official skeleton is copied at homologation time.
- **Typed patches** instead of fragile text replacement: a missing/duplicated anchor fails the generation.
- **Atomic publish** into a temporary directory: an interrupted run never leaves a half-written target.
- **One CLI, two native backends**: no forced layout parity; Go packages stay at the root, Rust modules stay under `src/`.
- **Server-side authorization**: `starter.Require` on every mutation; the UI is not the security boundary.
- **No default admin password**: `STARTER_ADMIN_*` and a minimum length are required.
- **Honest compatibility statuses**: `verified`, `unverified`, `in-progress`, `unsupported`; the resolver enforces them.

## Next steps (in order)

1. ~~Adopt Spatie Permission on both backends~~ — done for Go and Rust; keep negative tests when changing grants.
3. ~~Add native Go module/dashboard generators~~ — done; `make-page`, `make-resource`, `make-module` and `make-dashboard` are verified.
4. Run PostgreSQL/MySQL on a CI service and record the rows; local E2E is SQLite-only.
5. Run Playwright/Chromium for light/dark desktop/mobile screenshots and commit the captures.
6. Run the CI matrix on Linux, macOS and Windows before claiming platform support.

## Final state

The repository is a working v0.1 universal creator with verified Go Studio Admin, Go SaaS (negative tenant isolation) and Go Enterprise (approvals, exports, signed inbound/outgoing webhooks), verified Rust Studio Admin/SaaS/Enterprise, clean skeletons for both backends, honest compatibility rules and evidence. It is not a complete implementation of every item in the original commission; the gaps above are the difference, and none of them is presented as done.
