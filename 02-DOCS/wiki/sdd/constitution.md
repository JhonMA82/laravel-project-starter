---
type: constitution
title: rust-admin-starter — Constitution
description: Non-negotiables for the Rust Admin Starter v1 consolidation.
tags: [sdd, constitution]
timestamp: 2026-12-02T04:00:00Z
topic: sdd
status: ratified
version: 1.0.0
---

# rust-admin-starter — Constitution

Ratified provisionally in autopilot on 2026-12-02 from the accepted v1 consolidation brief
(`local://paste-1.md`). Ratification is a `review-after` item for the human.

## 1. Stack canon

- Laravel Rust `=0.1.4` is the foundation. Do not rebuild the framework, replace it with Axum, or fork it.
- Rust `1.99.0` (pinned by `rust-toolchain.toml`), editions 2024.
- Inertia 3 (`@inertiajs/react` 3.8.0, server adapter resolved by Laravel Rust), React 19, TypeScript strict.
- Vite Plus 1.8.0 / Vite Plus Core 8.3.8001, Tailwind CSS 4.3.3.
- Studio Admin (MIT, `arhamkhnz/next-shadcn-admin-dashboard`) is the visual system, adapted to Inertia. No Next.js or TanStack Start runtime.
- Generated applications are ordinary Laravel Rust projects: own source, dependencies, lockfiles, modules and deployment. The starter is a launch platform, never a runtime dependency.

## 2. Quality bar (the merge gate)

Every change must leave these green, or explicitly park the gap with evidence:

- Rust: `cargo fmt --check`, `cargo clippy --locked --all-targets -- -D warnings`, `cargo test --locked`.
- Frontend: `npm ci`, `npm run check`, `npm run types:check`, `npm run build`; Playwright suites where the change touches a surface.
- Generators: `python tools/verify_generated.py` for the affected profile, including dry-run and idempotency.
- Security: `cargo audit --file templates/base/Cargo.lock`, `npm audit` in both frontend trees.
- CI matrix: Linux, macOS, Windows; SQLite and PostgreSQL.
- Never delete, skip or weaken a gate to obtain green. Never replace a real integration with a mock to make a check pass.

## 3. Conventions

- Upstream-first: preserve Laravel Rust conventions and public APIs. Integrated upstream code carries provenance, revision and adaptation notes.
- Domain-first: a conventional business module needs a model, migration, policy, validation, resource descriptor and tests — not changes to the starter's internal engine.
- Agent-native: project knowledge lives in Agent Skills and `docs/`; skills are concrete, progressive-disclosure, and generated apps keep compatibility with Codex and equivalent agents.
- Verification-driven: a criterion without observed evidence is `pending`, never `done`.
- Minimal accidental complexity: no speculative abstractions, no empty scaffolding, no placeholder features presented as implemented.
- Boring, explicit code in Rust, Python and TypeScript. Server-side filtering, sorting and pagination.

## 4. Branching and shipping

- This repository ships directly on `main` (open by decision).
- Upstream Sync runs only in the starter repository; generated applications must not receive it.
- Generated applications update Laravel Rust through official framework tooling. No `starter upgrade`, no central update service, no proprietary update protocol.
- Outward actions (push, PR, release, repository administration) need explicit human authorization.
- The harness, knowledge-sync and agent configuration are not product code; keep them out of product commits.

## 5. Security and privacy floor

- Authentication, sessions, password hashing, email verification, password reset and policies use Laravel Rust primitives. No home-grown cryptography or 2FA.
- Every tenant-owned query is scoped server-side; frontend permission checks are ergonomics, never the control.
- Negative tests are mandatory for cross-tenant identifiers, cross-tenant relations and files, privilege escalation, revoked access, suspended organizations and quota races.
- Secrets never enter the repository, fixtures or logs. `.env.example` documents names only.
- Webhooks verify signatures over the raw body; API tokens are hashed, revocable and scoped.
- Dependency and license changes are reviewed before adoption.

## 6. UX and accessibility floor

- Studio Admin fidelity: tokens, presets, shell, data tables, forms, empty/error/loading states and responsive behaviour.
- Keyboard operable, visible focus, labelled controls, semantic headings, announced errors; light and dark themes.
- No fictional data in the functional dashboard. Demo data appears only in the optional gallery and is labelled.
- English and Spanish are first-class locales; locale selection changes real UI text, dates and numbers, not only a stored value.

## 7. Performance budgets

- List endpoints paginate, filter and sort in the database; no unbounded collection loads.
- Generated dashboards use aggregate queries scoped by organization; no BI engine.
- Frontend components avoid unnecessary client state; no speculative memoization.
- Docker images and CI jobs stay reproducible from lockfiles.

## 8. Knowledge and decisions

- ASDD artifacts live in `02-DOCS/wiki/sdd/`; the Knowledge map is `02-DOCS/wiki/index.md`.
- Durable decisions append to `02-DOCS/wiki/sdd/decisions.md`.
- Upstream provenance lives in `upstream/` (machine-readable) and `docs/research/` (human-readable); both must agree.
- Verification evidence lives in `docs/verification/` with the command, environment and result.

## Definition of Done

A change is done when all applicable statements hold:

1. It matches an approved spec and plan.
2. The four ASDD questions are answered and every acceptance criterion has an observed check.
3. The quality bar above is green on the touched surfaces.
4. Security negative paths are covered for the touched authorization/tenant surface.
5. Documentation and Agent Skills describe the shipped behaviour, not an aspiration.
6. No proprietary update path or generated-app runtime dependency exists.
7. Remaining gaps are recorded in the decision queue or the verification matrix — never hidden.

## Amendment log (append-only)

| Date | Version | Change | Why |
|------|---------|--------|-----|
| 2026-12-02 | draft | Draft generated by `rsc onboard`. | Initial harness install. |
| 2026-12-02 | 1.0.0 | Ratified provisionally from the v1 consolidation brief. | Autopilot run; human reviews after the fact. |
