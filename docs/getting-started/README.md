# Quick start

## Requirements

- Go 1.27+ to build `lps`.
- Go 1.27+ for a generated Laravel Go app.
- Rust 1.99+ with `rustfmt` and `clippy` for a generated Laravel Rust app.
- Node 22.18+, 24.11+ or 26+ and npm for the frontend.
- Git.
- SQLite (bundled by the drivers), PostgreSQL (16+ for the managed container,
  any supported server for an external DSN) or MySQL 8.
- Docker only when LPS must provision a local PostgreSQL/MySQL container. An
  explicit `LPS_DATABASE_URL` or a reachable external server never requires it.

## Build the creator

```sh
go build -o lps ./cmd/lps
./lps versions
./lps doctor
```

## Create

```sh
./lps new inventory \
  --backend go \
  --template studio-admin \
  --profile admin \
  --database sqlite
```

Without flags, `lps` opens an inline Huh v2 TUI wizard. It preselects `Laravel Go`, `Studio Admin`, `SQLite` and `Admin`, asks only for the missing decisions, and reviews the plan before writing. `Enter` confirms, `Ctrl+C` cancels, `Shift+Tab` returns, `Esc` clears a filter and arrows or `j`/`k` move. It preserves the shell context; below `50x12` it asks you to resize. The TUI is disabled by `--yes`, `--json` or `LPS_NO_INTERACTIVE`; `LPS_ACCESSIBLE=1` forces the plain line-by-line mode, `LPS_THEME=light|dark` pins the theme and `NO_COLOR` selects monochrome.

For an agent or script:

```sh
./lps new inventory \
  --backend rust \
  --template studio-admin \
  --profile admin \
  --database sqlite \
  --yes \
  --json
```

Use `--dry-run` to see the files and steps without writing. Use `--target` to choose the directory. The creator refuses an existing target. Run `lps setup` after creation (or `npm ci` in the project) before `lps dev`; direct `npm run dev`/`laravel dev` checks the same dependency and explains what is missing.

## Configure

```sh
cd inventory
../lps setup --target .
```

`setup` runs `npm ci`, `go mod tidy` or `cargo fetch`, migrations, and the production build. To create the first administrator, export `STARTER_ADMIN_NAME`, `STARTER_ADMIN_EMAIL` and a unique `STARTER_ADMIN_PASSWORD` before rerunning setup with `--skip-install --skip-build`.

## PostgreSQL without Docker

LPS does not require Docker when an external server already exists. Create the
restricted application role, the migrator role and the database with
`docs/upgrades/remediate-postgres-roles.sql`, then:

```sh
LPS_DATABASE_URL='postgres://app_user:…@db.internal:5432/app_db' \
LPS_MIGRATION_DATABASE_URL='postgres://app_migrator:…@db.internal:5432/app_db' \
./lps new inventory --backend go --template studio-admin --profile saas \
  --database postgres --yes --no-start
```

`LPS_DATABASE_URL` is authoritative: an unreachable or rejected server is an
error, never a silent local container. Migrations use the migrator DSN, which
LPS stores in `.lps/migrate.env` (mode `0600`, ignored by Git). The server and
workers only see the restricted DSN in `.env`.

Without either variable, a generated local DSN may use Docker only when the
daemon is available; otherwise LPS asks for an external DSN or SQLite. Run
`lps verify` after setup to repeat the runtime-role and RLS gate. The full
runbook is `docs/multi-tenancy/README.md` and
`docs/upgrades/postgres-roles.md`.

## Run

```sh
./lps dev --target .
```

The browser opens only after `/up` responds. Use `--no-browser` in CI or headless sessions.

## Verify

```sh
./lps verify --target .
```

## Clean vs Studio Admin

- `--template clean --profile clean`: the official skeleton only.
- `--template studio-admin --profile admin`: the administrative foundation verified for Go and Rust.
- `--template studio-admin --profile saas|enterprise`: Go and Rust, homologated on SQLite, PostgreSQL and MySQL.
