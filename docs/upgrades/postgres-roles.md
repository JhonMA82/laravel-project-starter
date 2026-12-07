# Remediating a privileged PostgreSQL DSN

Releases before the 2026-12 corrective closure started the managed PostgreSQL
container with `POSTGRES_USER=<application user>`. The official image makes that
user a superuser, and PostgreSQL lets superusers and `BYPASSRLS` roles ignore
every policy even with `FORCE ROW LEVEL SECURITY`. The application therefore
never exercised the database boundary.

LPS now refuses to declare such an application secure. This procedure converts
an existing project without deleting data, volumes or roles.

## 1. Diagnose (read-only)

Connect with the DSN from the project's `.env`:

```sql
select current_user, current_database(),
       r.rolsuper, r.rolbypassrls, r.rolcreaterole, r.rolcreatedb
from pg_roles r where r.rolname = current_user;

select c.relname, c.relrowsecurity, c.relforcerowsecurity,
       pg_get_userbyid(c.relowner) as owner
from pg_class c join pg_namespace n on n.oid = c.relnamespace
where n.nspname = 'public' and c.relkind = 'r'
  and c.relname in ('starter_documents','starter_notifications','starter_approvals',
                    'starter_exports','starter_webhook_inbox','starter_webhook_endpoints',
                    'starter_webhook_deliveries','audit_events');
```

If `rolsuper` or `rolbypassrls` is true, or the current user owns a protected
table, stop and remediate.

## 2. Back up and keep the volume

```sh
pg_dump --format=custom --file=app-before-rls.dump "$APP_DATABASE_URL"
```

For a managed container, keep the named volume. Do not remove the container or
the volume; it holds the only copy of the data until the procedure is verified.

## 3. Apply the role split

[`remediate-postgres-roles.sql`](remediate-postgres-roles.sql) creates or
updates the migrator and application roles, transfers ownership, sets the
grants and default privileges, revokes privileged memberships and removes
`PUBLIC` grants. Replace `APP_USER`, `APP_MIGRATOR`, `APP_DB`,
`NEW_APP_PASSWORD` and `NEW_MIGRATOR_PASSWORD`, then run it as a superuser:

```sh
psql "$BOOTSTRAP_URL" -v ON_ERROR_STOP=1 -f remediate-postgres-roles.sql
```

For a legacy LPS-managed container, the old application user is the superuser.
Run the same file inside the container:

```sh
docker cp remediate-postgres-roles.sql <container>:/tmp/remediate.sql
docker exec -it <container> psql -U <legacy_app_user> -d <app_db> \
  -v ON_ERROR_STOP=1 -f /tmp/remediate.sql
docker exec <container> rm -f /tmp/remediate.sql
```

The script is forward-only and idempotent; it never drops a role or a table.

## 4. Store the migrator DSN outside the runtime

Write the migrator connection to `.lps/migrate.env` (mode `0600`) or export
`LPS_MIGRATION_DATABASE_URL` when running `lps setup`:

```sh
printf 'DATABASE_URL=%s\n' "$MIGRATOR_URL" > .lps/migrate.env
chmod 600 .lps/migrate.env
```

The server, workers and scheduler load only `.env`, which keeps the restricted
application DSN. Do not put the migrator DSN in `.env`, `starter.json` or a
release manifest.

## 5. Rotate and verify

1. Update the application password in `.env` with the new DSN.
2. Run the pending migrations through the migrator:
   `lps setup --target app --skip-install --skip-build --skip-verify`.
3. Run `lps verify --target app`. The `secure` gate must report a restricted
   role and the protected table count; the RLS tests must pass.
4. Probe with the application DSN, without ORM filters:

   ```sql
   select count(*) from starter_documents;   -- 0 with no tenant set
   set role APP_MIGRATOR;                    -- must fail
   alter table starter_documents disable row level security; -- must fail
   ```

5. Keep the backup and the old credentials out of version control. Rotate any
   password that appeared in logs, tickets or shell history.

## 6. Rollback

If verification fails, restore the previous `.env` DSN and the `pg_dump`
backup. Ownership changes are reversible with `REASSIGN OWNED`; do not delete
the migrator role until every application using the database has been
converted.

## Cleanup of the old container label

Containers created before project hashes carry only `com.lps.managed=true` and
no `com.lps.project` label. LPS refuses to create a second container beside
them. After the procedure passes, either keep using the old container through
`LPS_DATABASE_URL` (the supported external path) or stop and remove it only
after confirming the new container mounts the same volume. Never remove the
volume.
