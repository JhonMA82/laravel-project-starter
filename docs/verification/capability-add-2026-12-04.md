# Capability addition — verification — 2026-12-04

This record covers `lps capabilities add` and `lps profiles list`. The creator
and both generated applications ran on Linux amd64. No PostgreSQL or MySQL
server was available; those rows remain `unverified` in the catalog.

## Creator checks

```sh
go build ./...
go vet ./...
gofmt -l cmd internal assets.go
go test ./internal/upgrade ./internal/cli ./internal/compose ./internal/catalog
```

Result: build, vet and formatting clean; all four packages `ok`.

The upgrade tests cover:

- Go `admin` → `saas` (`.env`, `.env.example` and `starter.json`; no `Cargo.toml`).
- Rust `admin` → `enterprise` (`tenancy` + `enterprise` features).
- Rust `admin` → `saas` adds the forward tenancy migration and its managed hash.
- A built plan writes nothing.
- A Clean template is refused with `unsupported`.
- An unknown capability is refused with `unsupported`.
- A missing `Cargo.toml` feature anchor is a `conflict`.
- A file edited after planning aborts before any write.

## Go Studio Admin → SaaS upgrade

Generated and migrated a Studio Admin app outside this repository, then:

```sh
lps capabilities add tenancy --target <app> --dry-run --json
lps capabilities add tenancy --target <app> --yes --json
```

Dry-run result: `admin` → `saas`, added `organizations, tenancy`, changes
`.env`, `.env.example`, `starter.json`.

Applied result:

```json
{
  "status": "ok",
  "result": {
    "applied": true,
    "profile": "saas",
    "changes": [".env", ".env.example", "starter.json"]
  }
}
```

`starter.json` then reports `profile: saas`, `tenancy: true` and the SaaS
capability set; `.env` reports `STARTER_PROFILE=saas` and
`STARTER_TENANCY=true`. A second request reports `already: [tenancy]` and no
changes.

```sh
go build ./...
go test ./tests/...
go test ./tests/feature -run 'Test(SwitchingOrganizationChangesTheSharedTenant|AnotherTenantsDocumentCannotBeDownloaded)' -v
```

Result: build and full feature suite passed; the two tenancy tests ran and
passed (they skip when the capability is off). This proves the upgrade changes
runtime behaviour, not only metadata.

## Rust Studio Admin → SaaS upgrade

Generated a Rust Studio Admin app and ran its migrations before the upgrade
(15 migrations, no organization tables). Then:

```sh
lps capabilities add tenancy --target <app> --yes --json
cargo run --locked -- migrate
cargo fmt --check
cargo clippy --locked --all-targets -- -D warnings
cargo test --locked
```

Applied changes: `.env`, `.env.example`, `Cargo.toml`
(`default = ["tenancy"]`), `database/migrations/0006_01_01_000000_add_tenancy_tables.rs`
and `starter.json`. The new migration created `organizations`,
`organization_memberships`, `organization_invitations` and
`organization_usage`.

Result: formatting, clippy and the full Rust suite passed, including
`tenant_roles_are_scoped_by_spatie_team_id` (not skipped).

### Defect found and fixed

The first test run after the upgrade failed because a fresh test database ran
the original feature-gated organization migration and the new forward
migration, creating duplicate `organizations` tables. The added migration now
checks `has_table` for each of the four tables before creating it. The final
`cargo test --locked` run passed on both a fresh test database and the upgraded
application database.

## CLI checks

```sh
lps profiles list --json
lps capabilities add tenancy --target <app> --dry-run --json
lps new demo --backend go --template clean --profile clean --database sqlite --non-interactive --json
```

Result: four profiles, a non-mutating plan (the manifest stayed on `admin`) and
a generated clean app. JSON stdout contained only the envelope; diagnostics and
prompts stayed out of it.

## Limits

- Capability addition is a profile transition on Studio Admin. A Clean app is
  refused rather than given an untested headless overlay.
- The Rust tenancy upgrade is the only path that adds a migration; the Go
  Studio tree already installed every table, so its upgrade is
  configuration-only.
- `lps capabilities add` is not a general template migration: adding Studio
  Admin to a Clean app, or importing an external design, remains unsupported.
- Enabling tenancy now runs a fail-closed preflight against the application
  database. It counts rows whose `organization_id` or `scope_id` is still 0 and
  refuses the plan while any exist, so ownership remains an explicit, reviewed
  data migration (see `docs/upgrades/tenancy-activation.md`).
