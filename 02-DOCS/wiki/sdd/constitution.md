---
type: constitution
title: laravel-project-starter — Constitution
description: Non-negotiables for the universal Laravel Go/Rust application creator.
tags: [sdd, constitution]
timestamp: 2026-12-04T20:00:00Z
topic: sdd
status: ratified
version: 1.0.0
---

# laravel-project-starter — Constitution

## 1. Stack canon

- The creator is a standalone Go executable (`lps`), built with the Go standard library plus Cobra, Huh and Lip Gloss. No Python, PHP, Composer or Node is required to install or run it.
- Generated backends use the pinned upstream versions in `upstream/upstream.lock`: Laravel Rust 0.2.0 and Laravel Go 0.2.0. A version may only move after the upstream audit and the generated-app checks pass for it.
- Generated frontends use Inertia 3, React 19, TypeScript strict, Vite Plus and the Studio Admin shadcn/ui component set.
- Databases: SQLite (default for single-tenant), PostgreSQL (default for SaaS/Enterprise), MySQL. A combination is supported only if it has a verified recipe in the compatibility matrix.
- No PHP, Composer or Python may be introduced into the runtime path of a generated application.
- Official Laravel mechanisms (packages, routes, middleware, migrations, commands, events, jobs, config) are preferred over custom infrastructure. Spatie packages are used when a verified package exists for the backend.

## 2. Quality bar

- A feature is done only with observed evidence: a command and its result, a test that was red and is now green, or a browser/HTTP observation. Claims without evidence are reported as unverified.
- Every generated application must build, migrate, test and run in a temporary directory outside this repository.
- The Go CLI must build for Linux, macOS and Windows on amd64; arm64 is claimed only when tested.
- Generated code must pass `gofmt`/`go vet`/`go test` (Go) or `cargo fmt --check`/`cargo clippy -D warnings`/`cargo test` (Rust), plus `npm run check`, `npm run types:check` and `npm run build` (frontend).
- No placeholder capabilities: a page, route or manifest exists only if the behaviour behind it exists.

## 3. Conventions

- Go: `internal/` for creator internals, `cmd/lps` for the entry point, table-driven tests, errors wrapped with context, no global mutable state.
- Embedded assets: every template, catalog and skill ships inside the binary through `go:embed`.
- Generated Go: packages at the root (`handlers/`, `models/`, `routes/`, `services/`, `starter/`), matching Laravel Go's documented structure.
- Generated Rust: the existing upstream module layout (`src/`, `src/starter/`, `database/migrations/`), never forced into Go conventions.
- Frontend: one component per file, shadcn/ui primitives reused, design tokens from the template, no parallel Next.js/TanStack server.
- Commits: conventional, one concern, no AI authorship trailers.

## 4. Branching & shipping

- Work lands straight on `main` for this repository, as declared by the workspace.
- Generated applications are independent repositories/directories; the creator never writes into them after generation except through explicit, reviewable upgrade commands.

## 5. Security & privacy floor

- Secrets never appear in manifests, logs, templates or committed files. `.env` is generated with mode 0600 and a random APP_KEY.
- Authentication and authorization are enforced server-side; hiding a menu is never authorization.
- Multi-tenant data access always carries an explicit tenant scope, with negative isolation tests.
- Uploads validate size, type and authorization; private documents are served through authorized handlers.
- Webhooks are signed, timestamped and replay-protected.
- Downloads used by the environment manager are verified when the upstream provides checksums/signatures; elevated operations ask for explicit authorization.

## 6. UX / accessibility floor

- Studio Admin preserves light/dark themes, keyboard navigation, visible focus, semantic landmarks, responsive layouts and empty/loading/error states.
- Every interactive page works without a mouse; command palette and dialogs trap focus correctly.
- Generated apps ship in English and Spanish (es-MX) where the template declares locales.

## 7. Performance budgets (where they matter)

- `lps --help` and `lps versions` start in under 150 ms on the reference Linux machine.
- Template composition of a clean app completes without network access; a Studio app adds no more than 300 files beyond the clean base.
- Generated list endpoints paginate server-side; no unbounded table loads.

## 8. Knowledge & decisions

- `docs/research/` holds the upstream audit, provenance and compatibility matrix; every version claim cites a source.
- `02-DOCS/wiki/sdd/decisions.md` is append-only; significant architecture choices are recorded there.
- Generated applications carry `AGENTS.md`, `starter.json` and capability-specific skills that describe the code that actually exists.

## Definition of Done (the merge bar `verify` runs against)

1. `go build ./...` and `go test ./...` green.
2. `lps new` dry-run and real generation verified for Go clean, Rust clean, Go Studio Admin and Rust Studio Admin on SQLite.
3. Each generated app builds its backend and frontend and applies migrations.
4. Admin authentication, users, roles and audit checks pass; SaaS tenant isolation has a negative test.
5. No generated file references a capability that is not installed.
6. Documentation matches the implemented command surface and compatibility matrix.
