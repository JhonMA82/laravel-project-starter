---
type: plan
title: OMP Supplier demo + remaining i18n
description: Executable demo outside the starter plus completion of EN/ES static surfaces.
tags: [sdd, plan, demo, i18n]
timestamp: 2026-12-02T06:40:00Z
topic: sdd
slug: productivity-demo-i18n
status: approved-autopilot
---

# Plan — OMP Supplier demo + i18n

## Constraints

- Demo app generated outside the repository (`/tmp/omp-supplier-demo`), not committed.
- Do not add a permanent starter runtime dependency; the demo uses generated-app facilities.
- Generic resource engine stays reusable; the demo adds a workspace module and one conditional link.
- No secrets; SQLite; tenant-scoped; permissions/audit on every mutation.
- i18n uses `studio/i18n.tsx`; no second library; dynamic data is not translated.

## Demo architecture

| Piece | Contract |
| --- | --- |
| Supplier + SupplierContact | Generated resources with tenant scope, permissions and audit |
| Document association | `documents::attach(..., Some(("suppliers", id)))` and `list_for_target` |
| Workspace | `GET /procurement/suppliers/{id}/workspace` loads supplier, contacts, documents |
| Domain action | `POST .../status` sets `active|suspended`, validates, audits, redirects back |
| Contact action | `POST .../contacts` creates a scoped contact and audits |
| Document actions | `POST .../documents` uploads; `GET .../documents/{doc}/download` downloads scoped |
| UI | Workspace page + "Workspace" link on the generic supplier detail |
| Verification | Rust route/auth tests + Playwright flow (create org/supplier, add contact, upload, suspend) |

## i18n tasks

Translate remaining static surfaces: Documents, Audit, Enterprise, Account, API tokens,
Notifications, Customer, Organization settings, Platform organizations, Error, Components and
AuthShell. Add dictionary keys for field labels, statuses, common errors and resource labels used by
the generated pages. Keep generated dynamic labels (resource names created by a user) unchanged.

## Tasks

| ID | Task | Done-check | Risk |
| --- | --- | --- | --- |
| T101 | Generate demo app with Procurement/Supplier/Contact/dashboard | generated files exist; `starter.json` says saas/tenancy | 1 |
| T102 | Add workspace Rust module + routes | `cargo fmt --check`, `cargo test --locked` compile | 2 |
| T103 | Add workspace React page + link | `npm run check`, `npm run types:check`, `npm run build` | 1 |
| T104 | Add Rust auth/route tests | `cargo test --locked` green | 1 |
| T105 | Add Playwright supplier flow | E2E green on SQLite | 1 |
| T106 | Translate remaining pages | `vp check` + typecheck green; EN/ES manual assertion | 1 |
| T107 | Record demo evidence and verification | `docs/verification/omp-supplier-demo.md` + progress | 0 |

## Risks

- Generic resource registration may conflict with a custom workspace route; use a distinct suffix.
- Tenant authorization needs an active organization in E2E; helper `createOrganization` covers it.
- Document upload requires a private disk and worker; the demo uses local + worker from `e2e_server.py`.
- Re-running the generator could overwrite generated mods; the demo is a snapshot and documents the extension.

## Execution result

T101–T107 complete. Demo `/tmp/omp-supplier-demo` verified with `cargo test --locked` and
Playwright 1/1; evidence copied to `docs/verification/omp-supplier-demo/`. i18n: 270 `t()` keys,
zero missing, `vp check`/typecheck/build green; admin 10/10 and SaaS 14/14 E2E after translation.
Commit `480b691`.
