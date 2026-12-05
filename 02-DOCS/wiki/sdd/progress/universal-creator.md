# Progress — universal-creator

## Decision queue

- [review-after] Q1 — Laravel Rust remains pinned at 0.1.4 while the official skeleton is 0.2.0; upgrade deferred, 02-DOCS/wiki/sdd/specs/universal-creator.md, T009
- [review-after] Q2 — Outgoing webhook retries use queue backoff; only the first attempt is exercised in the sync test queue, docs/verification/final-report-2026-12-04.md, T015
- [review-after] Q3 — MySQL and non-Linux generated applications are unverified in this environment, docs/research/compatibility-matrix.md, T020
- [review-after] Q4 — Studio visual screenshots were not re-run; Playwright specs exist, docs/verification/final-report-2026-12-04.md, T016
- [review-after] Q5 — Spatie packages are audited but not adopted; the verified RBAC/audit/documents remain, docs/research/spatie-package-audit.md, T019
- [review-after] Q6 — Go page/resource/module/dashboard generators are implemented and verified; the Rust native generator is still pending, README.md, T019
- [review-after] Q7 — Capability addition is a Studio Admin profile transition; Clean apps are refused until a verified headless overlay exists, docs/verification/capability-add-2026-12-04.md, T021

## Ledger

| ID | Status | Evidence |
| --- | --- | --- |
| T001 | done | `templates/{_go,rust}/{clean,studio}`, embedded `assets.go`; `go build ./...` |
| T002 | done | `internal/catalog` tests; unsupported/in-progress/verified resolution |
| T003 | done | `internal/cli` tests; JSON envelopes; exit codes |
| T004 | done | `internal/compose` tests; atomic publish; target refusal |
| T005 | done | `lps doctor --json`; target checks |
| T006 | done | `lps new` interactive/non-interactive; `--dry-run` |
| T007 | done | `templates list`, `capabilities list`, `versions`, `update` |
| T008 | done | Go clean generated, `go build`, `go test`, `npm types/build` |
| T009 | done | Rust clean generated, `cargo fmt/clippy/test`, `npm types/build` |
| T010 | done | Rust Studio admin/saas/enterprise generated; `cargo test`, frontend build |
| T011 | done | Go Studio login/dashboard/account; HTTP 302/200; tests |
| T012 | done | Go users/roles/audit; 403 negative; tests |
| T013 | done | Go notifications/documents/preferences/tokens; upload/download; tests |
| T014 | done | Go SaaS organizations/memberships/invitations/tenant scoping; negative document/audit isolation; HTTP flows; catalog verified |
| T015 | done | Go Enterprise implemented: approvals, queued CSV export, signed inbound/outgoing webhooks, replay protection, tenant isolation; catalog verified |
| T016 | partial | Shared frontend builds for both; browser screenshots not re-run |
| T017 | done | Go Studio AGENTS/skills/starter.json; Rust skills preserved |
| T018 | done | `lps verify` green in generated apps; `lps dev` `/up` 200 and cleanup |
| T019 | done | README, research docs, compatibility matrix, final report; Spatie Go/Rust and native page/resource generators documented; Rust/Go Playwright E2E executed (Rust 9+3 skipped, Go 7 passed; PostgreSQL not executed); Inline Huh v2 TUI with 50x12 floor, accessible/NO_COLOR modes and PTY evidence; Go `users.read` authorization fixed |
| T020 | done | CI/release config; local Linux matrix green (Admin, SaaS, Rust profiles); macOS/Windows/Postgres documented as pending |
| T021 | done | `lps capabilities add` with preflight/rollback, Go admin→saas runtime tests, Rust admin→saas forward migration and full cargo suite; `lps profiles list`; `--non-interactive`; docs/verification/capability-add-2026-12-04.md |

## Final commit

`d22f1f1 feat: add universal Laravel Go and Rust creator`

Go SaaS follow-up: tenancy implementation, isolation tests and catalog enablement.
