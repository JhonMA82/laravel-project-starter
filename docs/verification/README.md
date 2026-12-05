# Verification

The creator's evidence rule: a check that did not execute is **not run**, never **pass**.

## Creator

```sh
go build ./...
go test ./...
go vet ./...
gofmt -l cmd internal
```

## Generated applications

```sh
lps new demo --backend <go|rust> --template <clean|studio-admin> --profile <profile> --database <sqlite|postgres> --target /tmp/demo --yes
lps setup --target /tmp/demo
lps verify --target /tmp/demo
```

Then the app-specific evidence:

- Go: `go run . migrate`, `go test ./...`, HTTP login/dashboard, authorization 403, document ownership 404.
- Rust: `cargo check --locked`, `cargo test --locked`, `npm run types:check`, `npm run build`.
- Browser: Playwright screenshots only when Chromium runs; otherwise record the visual check as not run.

## Records

- `docs/verification/final-report-2026-12-04.md` — this release's report.
- `docs/verification/capability-add-2026-12-04.md` — `lps capabilities add` and `lps profiles list` evidence.
- `docs/research/compatibility-matrix.md` — the matrix and its evidence.
- `catalog/compatibility.yaml` — the executable rule the CLI enforces.

## Commands that count

A command counts only if it ran on the code in question after the last edit. Running the whole suite is not a substitute for running the test of the changed behavior. A generated app counts only if it lives outside this repository and still builds after the starter is removed from disk.
