---
type: progress
title: Upstream Sync — progress
description: Append-only execution ledger and decision queue.
tags: [sdd, progress, upstream]
timestamp: 2026-12-02T04:30:00Z
topic: sdd
slug: upstream-sync
status: in-progress
---

# Progress — Upstream Sync

## Decision queue

- [review-after] Q1 — Constitution ratified provisionally from the brief; human confirms after the run, `02-DOCS/wiki/sdd/constitution.md`, T000
- [review-after] Q2 — Autopilot spec approval and self-written verification references; human reviews the spec after the fact, `02-DOCS/wiki/sdd/specs/upstream-sync.md`, T000
- [review-after] Q3 — Tracked refs stay at the audited commits until a real update exists; no invented versions, `upstream/sources.toml`, T001
- [blocking] Q4 — Tier-2 change (CI workflows + root entry point) requires human approval before merge; merge stays parked, `rsc risk`, T011

## Ledger

- 2026-12-02: baseline audited. HEAD `a3e7f67`, Laravel Rust 0.1.4 is the latest published crate;
  skeleton `af5a71e…`, framework `0.x` `3693a2d…`, Studio Admin `57dba9d…` unchanged. CI run
  `46800731930`: 5/7 jobs green; enterprise `--examples` fails `vp check`, Windows fails `vp check`.

- 2026-12-02: implemented and verified. Manifest, lock, mappings, policies, `tools/upstream/`
  package, CLI dispatcher, 38 fixture tests, monitor/verification workflows, docs and
  `upstream-maintenance` skill. `upstream check` = skeleton/framework/Studio unchanged, Inertia
  3.11.0 manual update, Spatie incompatible reference. `upstream plan` = 0 safe, 61 preserve,
  0 conflict, 0 blocked. `sync --dry-run` writes nothing. `verify --group tests` green.
- 2026-12-02: frontend fixes verified. Overlay JSON formatted; generated enterprise app passes
  `vp check` (360 files), typecheck and build. `.gitattributes` proven to keep LF under
  `core.autocrlf=true`. Components split into 8 modules with `enterprise.tsx` barrel. EN/ES i18n
  for shell/auth/preferences/dashboard/users/roles/organizations; `vp check` green.
- 2026-12-02: added cross-tenant Customer E2E test guarded by `options.tenancy`; default generated
  locale set to `en` so the English Playwright selectors stay deterministic; verification passes
  `--locale en` explicitly.
- 2026-12-02: remaining gaps: Windows/macOS CI re-run (needs push), full Playwright/PostgreSQL,
  Docker, S3/Reverb, real OAuth/2FA, OMP Supplier demo, full page-by-page translation.
- 2026-12-02: integrated verification green. Admin/SQLite: fmt, clippy, 10 Rust tests, build,
  npm ci/check/types/build, 9/9 Playwright. SaaS + Customers/SQLite: 13/13 Playwright including
  cross-tenant Customer id isolation. Docker blocked by inactive daemon and password-protected sudo.
- 2026-12-02: committed `c35cae6` (`✨ Add upstream sync, modular components and EN/ES i18n`).
  Local commit only; not pushed. Tier 2 requires human approval before merge. Harness files
  (`.omp/`, `.rsc.json`, `01-TOOLS/`, `02-DOCS/`, `.gitignore` additions) stay outside the product
  commit.
- 2026-12-02: closing panel (correctness/security/tests) reviewed `c35cae6`. Security: symlink
  write-out, malformed-lock data loss, license-block write; correctness: dry-run/apply precedence,
  no-op lock churn, interrupt rollback, dead policies, unmatched verify group, rollback error,
  Windows npm, missing plan groups, i18n keys, locale redirect; tests: 10 coverage gaps. All fixed
  with regression tests; suite 55 tests. Review record:
  `02-DOCS/wiki/sdd/reviews/upstream-sync.md`. Human tier-2 approval still required.
- 2026-12-02: closing fixes verified. Admin E2E 10/10 (locale switch returns to the page);
  SaaS+Customers E2E 14/14; upstream suite 55 tests; cargo test in the template 9/9; npm check
  99 files; both `rsc spec gate` specs pass. Follow-up commit includes the panel fixes.
- 2026-12-02: follow-up commit `ee19729` (`🐛 Harden upstream sync and verify locale switching`)
  records the panel fixes: symlink containment, malformed lock rejection, license-block apply,
  dry-run/apply exclusivity, no-op lock idempotency, interrupt rollback, live policy knobs,
  unmatched verify group, Windows command resolution, plan groups, i18n keys and Redirect::back.
  Product tree clean except harness files. Not pushed.
- 2026-12-02: human authorized push with "si". Pushed `a3e7f67..ee19729` to
  `origin/main`. Triggered GitHub Actions run `46818543621` (Verify generated applications).
  Monitoring the matrix; results will be appended.
- 2026-12-02: CI run `46818543621` on `ee19729`: 7/8 jobs green. Windows failed exposing a
  framework/SQLx `InvalidPort` for in-memory SQLite. Replaced the test DB with a per-process
  `database/testing-<pid>.sqlite` file and ignored it; local `cargo test` green. Pushed
  `e4270a3`, CI run `46819926109` in progress.
- 2026-12-02: CI run `46819926109` on `e4270a3`: 7/8, Windows still failed because the relative
  path produced a backslash in SQLx's generated URL. Bare filename fix `2ecc309`; run
  `46821529968` in progress.
- 2026-12-02: CI run `46821529968` on `2ecc309`: Windows still failed. Root cause found in
  `laravel-rust-database` backend: relative SQLite paths are joined to an absolute Windows path
  before SQLx builds its URL, producing backslashes. Fix `e9f7159` passes an absolute path with
  forward slashes via `CARGO_MANIFEST_DIR`. Local `cargo test` green. Run `46823024585` finished
  **8/8 jobs green** (Linux, macOS, Windows, SaaS, dependencies, upstream, container).
- 2026-12-02: CI run `46823024585` on `e9f7159` **8/8 green**. Evidence commits followed:
  `507a3c9` (docs) and `d7a8e9b` (remove local ASDD artifacts from the product tree; files remain on
  disk). Docs-only CI run `46824176271` in progress; duplicate `507a3c9` run cancelled.
- 2026-12-02: OMP Supplier demo verified outside the repo (`/tmp/omp-supplier-demo`): generated
  SaaS app + Procurement/Supplier/SupplierContact/dashboard; custom workspace with contacts,
  documents and suspend/reactivate; permissions, tenant scope and audit; `cargo test --locked`
  green; Playwright 1/1. Evidence copied to `docs/verification/omp-supplier-demo.md` and
  `docs/verification/omp-supplier-demo/`.
- 2026-12-02: remaining i18n completed. 270 `t()` keys, zero missing; all static pages/components
  use `useI18n`; `vp check`, typecheck and build green. Product tree changes pending final commit.
- 2026-12-02: i18n and demo committed as `480b691` (`✨ Complete EN/ES UI and document OMP Supplier
  demo`). 270 `t()` keys, zero missing; admin E2E 10/10 and SaaS E2E 14/14 after the translation;
  demo app E2E 1/1. CI run `46829099376` in progress.
- 2026-12-02: CI run `46829099376` on `480b691` **8/8 green** (Linux, macOS, Windows, SaaS,
  dependencies, upstream, container). i18n 270/270 keys and OMP Supplier demo evidence are in
  `docs/verification/`. Final product HEAD: `480b691`.

- 2026-12-02: integration gaps closed. OAuth social login (Google/GitHub/Microsoft via
  framework drivers) with verified-email linking, `social_identities`, fake-provider test; email
  OTP 2FA (`two_factor_codes`, bcrypt hashes, 10-minute expiry, single use, 6/min limit) enforced
  on password and social logins, with gated Playwright coverage. S3-compatible upload/download
  worker flow verified against Moto; notifications verified over a Soketi/Pusher private channel
  without reload. Evidence: `docs/verification/integrations-2026-12-02.md`. Template Rust suite
  11/11; latest-template OTP E2E 1/1, access/account E2E 4/4 and social UI 1/1. Gaps that remain: real provider
  credentials (OAuth is fake-verified only), production Reverb/MinIO deployment rather than local
  compatible servers, and Windows/macOS CI for this uncommitted slice.

- 2026-12-02: adversarial auth review found one confirmed OAuth pre-hijack path: linking a
  verified provider email to an unverified local account left the attacker-chosen password
  valid. Fixed by rotating that account's password hash and clearing its remember token before
  login; regression test added. Re-review returned CONFIRMED FIXED, with session fingerprint and
  remember-cookie invalidation traced in laravel-rust 0.1.4. Social tests 2/2.
- 2026-12-02: committed product slice `8e6a80b` (OAuth, email OTP, integration evidence).
  Local verification on that commit: template Rust 11/11, admin E2E 7 passed/3 gated skips,
  SaaS+Customers E2E 11 passed/3 gated skips, npm check 102 files, upstream 55 tests. Not pushed;
  Windows/macOS/PostgreSQL/Docker and real provider deployments remain external checks.
- 2026-12-02: final local commits `8e6a80b` (implementation) and `9ba2623` (verification docs).
  Product tree clean apart from harness files. Not pushed: auth/security slice is Tier 2 and the
  decision queue requires human approval before it lands on `main`; CI on Windows/macOS therefore
  has not run for these commits.
- 2026-12-02: human approved push. Pushed `9ba2623` to `origin/main`; GitHub Actions
  run `46927612314` started. Dependencies and upstream jobs are green; portable/saas/container
  jobs are running.
- 2026-12-02: GitHub Actions run `46927612314` on `9ba2623` completed **8/8 jobs green**
  (dependencies, portable Ubuntu admin, portable Ubuntu enterprise, macOS, Windows, SaaS,
  upstream, container). One non-blocking annotation remains: the workflow passes an unsupported
  `clippy` input to the Rust toolchain action; clippy still passed because the verification script
  runs it directly.
- 2026-12-02: fixed the workflow's YAML flow mapping so `clippy` is passed inside `components`,
  committed `3222cc1` and pushed. GitHub Actions run `46929315143` completed **8/8 green** with
  zero code annotations; the only remaining annotation is macOS-arm64 runner capacity notice.
- 2026-12-02: added `tools/check_no_php.sh` and the `language-guard` CI job. It rejects
  `*.php`, `*.phtml`, `composer.json`, `composer.lock`, `artisan` and `vendor` outside
  `node_modules`, `target` and `.git`. Committed `afbd530`, pushed; GitHub Actions run
  `46932540931` completed **9/9 green** including the guard. Only annotation: macOS arm64 runner
  capacity notice, not a code warning.
