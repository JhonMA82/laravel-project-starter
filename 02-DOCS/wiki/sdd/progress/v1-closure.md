# Progress — v1 closure

- Spec: `02-DOCS/wiki/sdd/specs/v1-closure.md`
- Status: in progress; P0 secrets, Python removal, environment manager, unified
  install and Go foundation closed with executed evidence. PostgreSQL/RLS,
  MySQL, Windows/macOS and visual E2E remain open or blocked by the environment.

## Ledger

| ID | Status | Evidence |
| --- | --- | --- |
| C1 secrets | done | `go test ./internal/compose ./internal/redact`; plans/JSON have no secret; `.env` 0600; two projects differ |
| C2 Python removal | done | `go run ./cmd/legacy-check --root .`; `git ls-files '*.py'` empty; `go test ./internal/upstream`; `node --check` both E2E runners |
| C3 Rust generators | done | `cargo clippy --locked --all-targets -- -D warnings`; generated resource migration/tests passed in a copied app |
| C4 Environment Manager | partial | `go test ./internal/envmgr` (fake HTTP/runner, checksum, traversal, selective plan); real install not executed because both toolchains exist |
| C5 Unified install | done (Go) | `lps new` completed dependencies→verify for Go clean; `.lps/install.json`; `lps setup --json` one envelope and skipped stages |
| C6 Services | partial | `go test ./internal/services`; SQLite real, PostgreSQL/MySQL container path fake-tested; no Docker daemon locally |
| C7 Rust 0.2 | done | `cargo check/clippy/test --locked` in Studio; `cargo check --locked` generated Clean/Studio SQLite |
| C8 Go foundation | done | generated Go Studio `go test ./...`: auth flows, token API, RBAC, tenancy |
| C9 Shared frontend | done | `npm ci`, `npm run types:check`, `npm run build` in generated Studio; composition test |
| C10 Self-update | done (fake release) | `go test ./internal/selfupdate`; checksum, dry-run and atomic replace |
| C11 PostgreSQL/RLS | blocked | no local server or Docker daemon; CI job added, not executed; RLS not implemented |
| C12 Windows/macOS/MySQL | not run | no runners or services in this environment |

## Next

1. Run the CI PostgreSQL matrix and implement connection-scoped RLS context.
2. Run Windows/macOS release installs and MySQL homologue.
3. Re-run Playwright E2E for both backends without Python and capture visuals.
4. Homologate additional Spatie packages with real integration tests.
