---
name: studio-admin-architecture
description: Work on a Studio Admin Laravel Rust application, choose the module that owns a change, or diagnose the stack. Use before editing a generated app; not for changing the starter repository itself.
---

# Studio Admin architecture

## When to use

- First change in a generated application.
- Deciding whether a change belongs to the framework, `src/starter`, or a domain module.
- Debugging routing, Inertia rendering, migrations or startup.

## Read first

- `README.md` — profiles, quick start, module commands.
- `docs/architecture/README.md` — layer contracts.
- `src/app.rs` — framework registration, sessions, migrations, Inertia.
- `src/starter/mod.rs` — module routes and dashboard composition.
- `AGENTS.md` — runtime rules for coding agents.

## Map

| Layer | Location | Owns |
| --- | --- | --- |
| Framework | `laravel-rust` crate | routing, session, ORM, validation, jobs, policies |
| Starter | `src/starter/` | access, tenancy, audit, documents, notifications, API, enterprise |
| Generated domain | `src/starter/generated/` | models, handlers, permissions produced by the CLI |
| UI | `resources/js/pages/Starter/` | Inertia pages |
| Components | `resources/js/components/` | application, data-tables, forms, dashboards, feedback |
| Contract | `tools/starter-catalog.json` | modules, resources, dashboards |

## Conventions

- Register routes through the existing module; do not create a parallel router.
- Validate with `#[laravel::input]`; authorize with policies/grants on the server.
- Scope tenant data before filtering or counting.
- Write migrations forward; never edit an applied migration.
- Mutations that matter write an audit event in the same transaction.
- Keep TypeScript strict; no `any` to silence a contract.

## Verified commands

```sh
cargo check --locked
cargo fmt --check
cargo clippy --locked --all-targets -- -D warnings
cargo test --locked
npm run types:check
npm run check
npm run build
cargo run --locked -- migrate
```

## Common errors

| Symptom | Action |
| --- | --- |
| Page prop missing | Check the handler `props!` and the shared middleware |
| 419/CSRF | Use Inertia forms; do not hand-roll mutating fetches |
| Migration checksum | Add a new migration instead of editing |
| Type error after generation | Re-run the generator, then `npm run types:check` |

## Acceptance

- `cargo fmt --check`, `cargo clippy --locked --all-targets -- -D warnings` and `cargo test --locked` pass.
- The change has a test at the right layer.
- No frontend-only authorization.
- No edit to generated lockfiles by hand.

## References

`docs/architecture/README.md` · `docs/modules/README.md` · `docs/testing/README.md`
