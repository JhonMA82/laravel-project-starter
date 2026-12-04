---
name: create-module
description: Create a cohesive domain module that groups resources, handlers, policies and navigation. Use when a feature is larger than one table; not for a single conventional CRUD resource.
---

# Create a module

## Command

```sh
python tools/starter.py make:module procurement --label Procurement --dry-run
python tools/starter.py make:module procurement --label Procurement
```

`--spec` accepts a JSON module descriptor. Without resources the module only creates its registry
entry and source folder; add resources with `make:resource --module procurement`.

## Structure

```text
src/starter/generated/<module>/
  mod.rs            module routes and exports
  <resource>.rs     one file per resource
resources/js/pages/Starter/Generated/
  <Resource>Index.tsx / <Resource>Form.tsx / <Resource>Show.tsx
  Dashboard<Module>.tsx
tools/starter-catalog.json
```

## Rules

- A module owns its domain rules; shared infrastructure owns validation, scoping and audit.
- Register routes once in the generated `mod.rs`; do not add a second router.
- Navigation is derived from the catalog; no manual sidebar edit.
- Generate only the files the module needs; remove unused generated artifacts.
- Policies live with the module when they express domain rules; generic grants stay in `access.rs`.

## Add a domain action

1. Add the handler in the module file.
2. Validate input with `#[laravel::input]`.
3. Authorize with the resource permission.
4. Scope the query by tenant before reading or writing.
5. Persist and audit in one transaction.
6. Add a Rust integration test and a browser path if it is user-visible.

## Acceptance

- `python tools/starter.py doctor` passes.
- `cargo test --locked` covers the module.
- The module appears once in navigation and the catalog.
- No empty directories or placeholder files are left behind.

## References

`docs/modules/README.md` · `docs/architecture/README.md` · `src/starter/generated/mod.rs`
