# Quick start

## Requirements

- Go 1.27+ to build `lps`.
- Go 1.27+ for a generated Laravel Go app.
- Rust 1.99+ with `rustfmt` and `clippy` for a generated Laravel Rust app.
- Node 22.18+, 24.11+ or 26+ and npm for the frontend.
- Git.
- SQLite (bundled by the drivers) or PostgreSQL 18.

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
- `--template studio-admin --profile saas|enterprise`: Rust only in this release; Go refuses it until tenancy/enterprise are homologated.
