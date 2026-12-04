---
name: testing
description: Choose and run the right test layer for Rust Admin Starter changes. Use when adding a feature, fixing a bug or preparing a release; not for bypassing a failing gate.
---

# Testing

## Layers

| Layer | Tool | Proves |
| --- | --- | --- |
| Unit | `cargo test --locked` | validation, scoping, redaction, pure rules |
| Integration | `cargo test --locked` with `RefreshDatabase` | routes, policies, migrations, persistence |
| Browser | `npm run test:e2e` (Playwright) | real server, worker, auth and UI path |
| Frontend | `npm run check`, `npm run types:check`, `npm run build` | contracts, lint, production bundle |
| Generation | `python tools/verify_generated.py` | profiles scaffold, compile and run |

## Rules

- Reproduce a bug at the lowest layer that shows it.
- Assert authorization negatives, not only the happy path.
- Use real SQLite/PostgreSQL and a real worker; mocks do not verify queue recovery.
- Playwright needs a running server and worker; `tools/e2e_server.py` orchestrates the test app.
- Never disable a test or delete an assertion to get green.
- A test that only asserts a string echo or a route exists is not coverage; assert the outcome.

## Commands

```sh
cargo fmt --check
cargo clippy --locked --all-targets -- -D warnings
cargo test --locked
npm run check
npm run types:check
npm run build
npm run test:e2e
python tools/verify_generated.py --profile admin --database sqlite --no-customers --browser
```

PostgreSQL uses `STARTER_E2E_DATABASE_URL` with a disposable database.

## Acceptance

- The new behavior fails before the fix and passes after it.
- Authorization/tenant negatives run in the same suite.
- `verify_generated.py` passes for every affected profile.
- Remaining platform limits (macOS, Windows, Docker, realtime) are recorded as pending, not claimed.

## References

`docs/testing/README.md` · `tests/` · `playwright.config.ts`
