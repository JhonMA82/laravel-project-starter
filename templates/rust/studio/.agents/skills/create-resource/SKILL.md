---
name: create-resource
description: Generate a persisted administrative resource from a field list or JSON spec. Use for CRUD, catalogues and list/detail/form modules; extend generated files for custom domain behaviour.
---

# Create a resource

## Command

```sh
python tools/starter.py make:resource Supplier \
  --module procurement \
  --fields 'name:string,email:email,status:enum(active|inactive),notes:text?' \
  --audit --tenant --tests --dry-run
```

Remove `--dry-run` to write. Every resource gets permissions built in; `--permissions` is accepted
for compatibility. `--tenant` requires an enabled tenancy profile. `--spec` accepts a JSON
descriptor instead of `--fields`.

## Field grammar

`name:type`, `name:type?` for optional, `name:enum(a|b)`, `name:relation:Model`, and the types in
`tools/starter.py` (`string`, `text`, `email`, `int`, `bool`, `date`, `datetime`, `decimal`,
`json`, `file`). Invalid names or types fail before any file is written.

## Generated files

| File | Purpose |
| --- | --- |
| `src/starter/generated/<module>/<resource>.rs` | model, validation and handler |
| `src/starter/generated/mod.rs` | route registration |
| `resources/js/pages/Starter/Generated/<Resource>*.tsx` | index, form, detail |
| `database/migrations/*_<resource>.rs` | forward migration |
| `tools/starter-catalog.json` | module/resource registry |
| `tests/...` with `--tests` | generation and permission coverage |

## After generation

```sh
cargo run --locked -- migrate
cargo test --locked
npm run types:check
python tools/starter.py make:dashboard <module> --resources <module>.<resource>
```

## Extend without fighting the engine

- Keep conventional CRUD in the descriptor; the shared handler stays small.
- For a custom rule, edit the generated Rust handler and add a unit/integration test.
- For a custom screen, replace the generated page component; keep the Inertia props contract.
- Never edit `resources.rs` to add a per-resource business rule; use the generated module.
- Re-running the generator updates the catalog; review the diff instead of overwriting custom code.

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
