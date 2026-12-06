# Tenancy activation on an application with data

`lps capabilities add tenancy --target app` reads `starter.json` and, before it
plans any file change, inspects the database configured in the application's
`.env`. Activation is fail-closed: the command refuses to switch the profile
while rows or files still have no organization.

## Preflight

- Go Studio: every table with an `organization_id` column except `audit_events`.
- Rust Studio: every table with a `scope_id` column except `audit_events`.
- The count treats `NULL` and `0` as unowned. `starter_api_tokens` is included:
  a token at scope 0 changes visibility when tenancy activates.
- SQLite, PostgreSQL and MySQL are read directly. A missing SQLite file means
  there is no data yet. An unreachable configured server is a `conflict`, not a
  silent pass.
- `--dry-run` runs the same read-only preflight and writes nothing.

Example refusal:

```json
{
  "status": "error",
  "error": {
    "code": "conflict",
    "message": "tenancy cannot be enabled while 2 unowned items remain",
    "details": ["starter_notifications: 2"],
    "hint": "assign ownership with a reviewed forward data migration ..."
  }
}
```

## Assigning ownership

1. Back up the database and the storage disk.
2. Choose the organization. Go Admin already has the organization tables: pick
   or create the row and note its id. Rust Admin first applies
   `database/migrations/0006_01_01_000000_add_tenancy_tables.rs` (shipped by the
   same upgrade plan) and creates the organization row before enabling the
   profile.
3. In one forward-only migration or transaction, set `organization_id` (Go) or
   `scope_id` (Rust) on every listed table to that id. Preserve relations and
   composite keys; do not assign a table whose owner is ambiguous.
4. Rust documents live under `scopes/<scope>/documents`: move the files from
   `scopes/0/documents/` to the chosen scope and update
   `starter_documents.object_key`. Go documents use `documents/<file>` and only
   need the row update.
5. Keep the application offline while rows and files change.
6. Rerun `lps capabilities add tenancy --target app --yes`. The preflight must
   report no unowned rows.
7. Run the migrations, `lps verify`, and the tenant-isolation tests before
   opening access. For PostgreSQL, also connect the app with a non-superuser
   role so RLS applies.

## Not automatic

The local file scan covers `storage/app/private/scopes/0`. S3 objects are not
scanned: revoke or move them as part of the authorized mapping.

The command never chooses an organization and never rewrites rows or files. If a
row has no unambiguous owner, stop and obtain an authorized mapping. Platform
audit rows (`audit_events` at scope 0) are intentionally excluded.
