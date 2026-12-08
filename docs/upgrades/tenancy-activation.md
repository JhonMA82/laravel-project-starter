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

## Private storage

The preflight reads `FILESYSTEM_DISK` from `.env` and is fail-closed:

- `local`: counts every file under `storage/app/private/scopes/0`. A missing
  directory means there are no files yet; a permission or I/O error is an
  error, never an empty result.
- `s3`: the CLI first runs the generated app's `starter:storage:inventory`
  with the configured disk and credentials. The app reports `complete`,
  `generated_at`, `objects`, `unowned` and `missing`. For PostgreSQL and MySQL
  the CLI also reads the authoritative document keys through
  `.lps/migrate.env` and recomputes both discrepancies, so RLS or an active
  tenant filter cannot hide rows and shrink the `missing` set. If that
  connection is absent, activation is blocked; the operator can still pass a
  reviewed file.
- Any other disk: blocked with the disk name; verify its objects through the
  provider or switch to a supported disk.

A reviewed `--storage-inventory` file is an offline alternative, never a way to
skip the contract. It must declare `"disk": "s3"`, `"complete": true`, a
`generated_at` (RFC3339) or `generated_at_unix` no older than 24 hours, a
`prefix` that is empty or ends in `scopes/0/`, and both `unowned` and
`missing` lists. Keys must be non-empty, inside the prefix and free of
duplicates or overlaps. An empty `{}` is not evidence of an empty bucket and is
rejected with a request to regenerate the file.

`scripts/s3-inventory.sh` lists with pagination, subtracts the keys already
mapped to a tenant and now also reports the owned keys whose object is absent.
The `owned-keys.txt` input must be the authoritative list produced through the
migrator connection, not the RLS-filtered runtime role.

```sh
AWS_ENDPOINT_URL=http://127.0.0.1:9090 \
  scripts/s3-inventory.sh lps-test scopes/0/ owned-keys.txt s3-inventory.json
lps capabilities add tenancy --target app --dry-run \
  --storage-inventory s3-inventory.json
```

1. List objects under the application's configured bucket and prefix, not the
   whole bucket. Record key, owner metadata, size and last modification.
2. Compare the listing with `starter_documents.object_key` (Rust) or the stored
   path (Go). Flag objects without a row, rows without an object, and objects
   whose prefix belongs to another organization. Both `unowned` and `missing`
   block activation.
3. Map every orphan to an organization with a written, reversible plan. Do not
   copy, move or delete an object until the mapping is approved.
4. Apply the mapping in one reviewed transaction/migration, updating rows and
   object keys together. Verify a sample download with each affected
   organization; cross-tenant access must fail.
5. After both lists are empty and the mapping is verified, enable tenancy and
   run `lps verify`.

The preflight never chooses an organization and never rewrites rows, files or
objects. Platform audit rows (`audit_events` at scope 0) are intentionally
excluded.
