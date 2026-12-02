---
type: review
title: Upstream Sync + consolidation — closing review
date: 2026-12-02
status: findings-fixed
commit: c35cae6104e6209ce8f4359a188eeec7173e16c7
---

# Closing review

Panel: `refuter-correctness`, `refuter-security`, `refuter-tests`. Each reviewed commit
`c35cae6` from a fresh context, without the builder's conclusions. Findings were reproduced, then
fixed in the working tree with regression tests.

## Security lens

| Finding | Resolution |
| --- | --- |
| `safe_join` resolved symlinks before the guard, allowing a write outside the mapped tree | Lexical-component symlink rejection; `compare_source` reports a conflict; regression test |
| Invalid/merge-conflicted `upstream.lock` silently became an empty lock and could be overwritten | `load_lock` only returns empty when the file is absent; invalid TOML raises; regression test |
| A license-blocked source still had its other files written | `apply_plan` skips all safe items from a blocked source; regression test |

## Correctness lens

| Finding | Resolution |
| --- | --- |
| `sync --apply --dry-run` ignored the safety flag | Flags are mutually exclusive; regression test |
| No-op `sync --apply` rewrote lock timestamps | `advance_lock` only writes when ref/resolved/license digest changes; regression test |
| `KeyboardInterrupt` bypassed rollback | `BaseException` is rolled back and re-raised; regression test |
| Dead `[sync]` policy keys | `protected_kinds`, `block_on_license_change` and `advance_lock_on_partial` are read by code |
| `verify --group <unmatched>` exited 0 | CLI returns 2 with a diagnostic; regression test |
| Rollback failure claimed success | Distinct error naming unrestored paths; no silent `continue` |
| Bare `npm`/`python3` on Windows | `npm.cmd`/`sys.executable` resolution in the verify runner |
| `own`/`generated` absent from plan JSON | New groups in plan/diff/report |
| Spanish appearance options and “Forgot password?” missing keys | Dictionary keys added |
| Language switch navigated away from the current page | `preferences::update` redirects back |
| `checked_at` not exposed | `SourceState` now emits `recorded_at`/`checked_at` |

## Tests lens

Closed gaps: CLI `sync --apply`/`--dry-run` polarity, `verify` exit code and unmatched group,
status JSON fields, plan grouping, report verification section, lock provenance, license state,
compatible positive case, symlink conflict, interrupt rollback, backup artifact, generated-app
exclusion of `tools/upstream.py` and upstream workflows. Stale test counts corrected.

## Remaining

- Tier 2: a human must approve before push/merge. This review is agent evidence, not human approval.
- Docker verification blocked by the environment (daemon unavailable; sudo password).
- Windows/macOS CI and PostgreSQL E2E require CI execution.
- Page-by-page translation and dynamic resource labels remain partial.
