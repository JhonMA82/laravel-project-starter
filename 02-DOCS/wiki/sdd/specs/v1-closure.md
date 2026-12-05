# Spec — v1 closure (corrective audit)

- Status: approved (up-front authorization in the corrective order, 2026-12-04)
- Source: `/home/you/Downloads/laravel-project-starter-omp-correctivo.md` (audited HEAD `dc9aedb5`)
- Supersedes: partial closure recorded in `progress/universal-creator.md`
- Rule: no finding is closed without an executed command; blocked evidence stays blocked.

## Problem

The audited 1.0 candidate composes files but does not deliver a complete install:
secrets leak into `.env.example` and plans, Python remains operational in
maintenance/generators/E2E, `doctor --fix` prints instructions, install is split
across `new`/`setup`/`dev`, and PostgreSQL/tenancy are not homologated. A user
cannot download `lps`, choose Go or Rust, and end with a migrated, built,
runnable application in an environment without the other toolchain or Python.

## Goals

1. A user runs one Go binary and ends with a running application.
2. No operational Python, PHP or Composer anywhere in the product.
3. No secret in a plan, JSON envelope, log, versioned file or CI artifact.
4. Toolchains and services are resolved selectively and installed only with consent.
5. Catalog combinations are only offered when backed by executed evidence.

## Out of scope

- Real releases/publishing, production credentials, force pushes.
- Billing providers, RAG, MCP, enterprise SSO, database-per-tenant.
- MySQL/Windows/macOS claims without executed evidence.

## Acceptance criteria

| ID | Criterion | Proof |
| --- | --- | --- |
| AC1 | `.env.example` has placeholders; `.env` holds unique random APP_KEY and DB credentials; plans/JSON contain no secret values | Go tests + grep of dry-run JSON |
| AC2 | Two generated projects never share APP_KEY or provisioned credentials | Go test |
| AC3 | No tracked operational Python; CI gate fails on regressions | `lps legacy-check`, `git ls-files` |
| AC4 | Upstream maintenance runs as Go commands with status/check/diff/plan/sync/verify/report | `go test ./internal/upstream/...` + command run |
| AC5 | E2E for both backends starts from Node ESM without Python | `node --check`, Playwright run |
| AC6 | Rust generators are native app commands; no Python in the generated app | `cargo test` + generation run |
| AC7 | Requirement plan derives from the selected backend/DB/profile; doctor --fix installs or explains authorization; --dry-run mutates nothing | Go tests with fake executors |
| AC8 | `lps`/`lps new` compose+setup by default; `setup --json` emits one final result; stage resume is idempotent | CLI tests |
| AC9 | Service provisioning supports SQLite/PostgreSQL/MySQL with unique credentials and readiness checks | Go tests + CI PostgreSQL job |
| AC10 | Tenancy context is server-derived and RLS applies on PostgreSQL | Migration + tests (CI) |
| AC11 | Generated apps are standalone: moved outside the repo, no LPS/Python/other toolchain | E2E autonomy test |

## Constraints

- Boring Go stdlib; no new dependency unless justified.
- Generated apps stay native: no custom runtime, plugin system or ORM.
- Evidence over claims: a skipped check is `not run`, never `passed`.
