---
name: create-resource
description: Generate a persisted administrative resource from a field list or JSON spec. Use for CRUD, catalogues and list/detail/form modules; extend generated files for custom domain behaviour.
---

# Create a resource

## Command

```sh
cargo run -- starter:make-resource Supplier \
  --module procurement \
  --fields 'name:string,email:email,status:enum(active|inactive),notes:text?' \
  --audit --tenant --dry-run
```

Remove `--dry-run` to write. Every resource gets the shared permission checks. `--tenant` requires
a tenancy-enabled profile; `--no-tests` skips the generated acceptance test. Invalid names or
duplicate fields fail before any file is written.

## Field grammar

`name:type`, `name:type?` for optional, `name:enum(a|b)`, `name:relation(table)`. Supported types:
`string`, `text`, `email`, `int`, `decimal`, `bool`, `date`, `datetime`, `uuid`, `enum`, `json`,
`relation`. Invalid names or types fail before any file is written.

## Generated files

| File | Purpose |
| --- | --- |
| `src/starter/generated/<module>/<resource>.rs` | model, descriptor and routes |
| `src/starter/generated/mod.rs` | deterministic module/route registry |
| `resources/js/types/generated/<module>/<resource>.ts` | TypeScript contract |
| `database/migrations/*_create_<table>_table.rs` | forward migration |
| `tools/starter-catalog.json` | module/resource registry |
| `tests/generated_<table>.rs` | migration, 401 and 403 coverage |

## After generation

```sh
cargo run --locked -- migrate
cargo test --locked
npm run types:check
cargo run -- starter:make-dashboard <module> --resources <module>.<resource>
```

## Extend without fighting the engine

- Keep conventional CRUD in the descriptor; the shared handler stays small.
- For a custom rule, edit the generated Rust handler and add a unit/integration test.
- For a custom screen, replace the generated page component; keep the Inertia props contract.
- Never edit `resources.rs` to add a per-resource business rule; use the generated module.
- The generator never overwrites existing files; to regenerate, move the old file aside or use a new name.

## Security

- `--tenant` resources scope queries by the active organization; verify with a negative test using
  another tenant's id.
- Permissions are server-enforced; `PermissionGate` is ergonomics only.
- `--audit` records create/update/delete with the actor; do not log secrets.

## Acceptance

- `make:resource --dry-run` lists exactly the expected files.
- Migration applies on a clean database.
- CRUD path works in the browser and rejects an out-of-scope id.
- Generated TypeScript types are imported by the page (no dead contracts).

## References

`docs/resource-generator/README.md` · `src/starter/resources.rs` · `docs/security/`
