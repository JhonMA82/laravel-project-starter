---
type: verification
title: Upstream Sync + v1 consolidation — verification
date: 2026-12-02
status: pass-with-limits
commit: c35cae6104e6209ce8f4359a188eeec7173e16c7
---

# Verification

| Check | Command | Result |
| --- | --- | --- |
| Upstream suite | `python -m unittest discover -s tests/upstream -v` | 55 tests OK |
| Upstream policy | `python starter.py upstream verify --group tests` | pass |
| Manifest/status | `python starter.py upstream status --json` | 7 sources parse |
| Detection | `python starter.py upstream check --json` | skeleton/framework/Studio unchanged; Inertia 3.11.0 update; Spatie incompatible |
| Plan | `python starter.py upstream plan` | 0 safe, 61 preserve, 0 conflict, 0 blocked, 3 manual, 2 reference |
| Dry-run | `python starter.py upstream sync --dry-run` | writes nothing |
| Report | `python starter.py upstream report --output …` | Markdown generated |
| Base frontend | `npm run check` | 98 files formatted; 84 lint/type clean |
| Generated overlay | `verify_generated --profile enterprise --examples` | 360 files formatted; 340 clean; typecheck/build pass |
| Integrated admin | `verify_generated --profile admin --database sqlite --no-customers` | fmt, clippy, 10 Rust tests, build, npm checks pass |
| E2E admin | same + `--browser` | 9/9 Playwright |
| E2E SaaS | `--profile saas --database sqlite --browser` | 14/14 Playwright incl. i18n and cross-tenant Customer |
| GitHub Actions | run `46823024585` on `e9f7159` | 8/8 jobs green: Linux, macOS, Windows, SaaS, dependencies, upstream, container |
| Spec gate | `rsc spec gate` | 2/2 specs pass |
| CRLF | simulated clone with `core.autocrlf=true` | LF preserved; CRLF tree reproduces CI failure |

## Limits

- Windows/macOS CI verified green in run `46823024585`.
- Docker verified in CI (container job); local daemon inactive.
- PostgreSQL E2E not run in this session.
- S3/MinIO, Reverb, real OAuth/2FA, commercial payments, OMP Supplier demo not executed.
- Page-by-page translation and dynamic resource labels partial.
