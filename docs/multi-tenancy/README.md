# Multi-tenancy

## PostgreSQL identities

A generated SaaS application never connects to PostgreSQL as the bootstrap
superuser. LPS provisions three identities when it manages the container and
expects the same split for an external server:

| Identity | Purpose | Required attributes |
| --- | --- | --- |
| bootstrap | Create the database, roles and initial grants | Superuser, used only for provisioning |
| migrator | Owns the schema and runs migrations | `NOSUPERUSER NOCREATEROLE NOBYPASSRLS`, `CREATEDB` so the test harness can create its copies |
| application | HTTP, Inertia, API, workers and scheduler | `NOSUPERUSER NOCREATEDB NOCREATEROLE NOBYPASSRLS`; no membership in a privileged role; does not own protected tables |

The application DSN lives in `.env`. The migrator DSN lives in
`.lps/migrate.env` (mode `0600`, ignored by Git) and is passed only to the
migration child, never to the server, workers or SSR processes. `lps setup`
runs the migrations through the migrator and then executes the `secure` stage
with the exact application DSN from `.env`.

The `secure` stage queries the runtime identity and fails when it is a
superuser, has `BYPASSRLS` or `CREATEROLE`, can `SET ROLE` to a privileged
role, owns a protected table or lacks DML on one. It also requires RLS on every
protected table. `lps verify` repeats the same gate, so a copied or manually
edited `.env` cannot silently bypass it.

## Managed containers

`lps` starts PostgreSQL with a bootstrap identity, writes an intent journal
before `docker run`, creates the migrator and application roles with different
passwords, and records only the container, port and application identity in
`.lps/services.json`. The journal never contains a password. The bootstrap credential stays in
`.lps/container.env` (mode `0600`, ignored by Git) so a later resume can
reconcile the container and rotate the role passwords; the application never
loads that file. A resume starts an existing stopped container and reapplies the
idempotent grants; it never deletes the volume.

Containers created by older LPS releases used the application DSN as
`POSTGRES_USER` (a superuser) and have no project label. They are refused
instead of being duplicated. Follow `docs/upgrades/postgres-roles.md`.

## External servers

Set `LPS_DATABASE_URL` for the restricted application DSN and, when you have
one, `LPS_MIGRATION_DATABASE_URL` for the migrator. An explicit external DSN
never falls back to Docker: an authentication, database or privilege failure is
reported before toolchains are installed. `lps setup` persists the migrator DSN
in `.lps/migrate.env` and leaves the external server untouched.

The minimum role split is the same as above. The repository ships
`docs/upgrades/remediate-postgres-roles.sql` with the grants and ownership
transfer; replace its placeholders and review it before running it.

## Row level security

Go:

- `starter_documents`, `starter_notifications`, `starter_approvals`,
  `starter_exports`, `starter_webhook_inbox`, `starter_webhook_endpoints` and
  `starter_webhook_deliveries` use a `tenant_isolation` policy for reads and
  writes.
- `audit_events` limits reads to the active organization and keeps inserts
  open, because platform actions audit another organization. The table stays
  append-only.
- `starter_api_tokens` is outside RLS: bearer and webhook requests must resolve
  the token before the organization is known. The unguessable hash limits that
  lookup and the row only supplies the tenant for later queries.
- The active organization travels in `app.organization_id`.
  `tenant.WithDBTenant` opens a transaction, sets it with `SET LOCAL`, and runs
  the web request, API call, export job and webhook delivery inside it. Pooled
  connections never keep the setting.
- Protected tables use `FORCE ROW LEVEL SECURITY`, so their owner is also
  subject to the policies. The application role must not be the owner: an
  owner could disable the policies.

Rust:

- `tenancy::authorize` checks membership and the active organization;
  `Scope::query` adds the application predicate; `authorize_stored` rechecks
  membership for jobs and external credentials.
- Migration `0008` protects every table with a `scope_id` column. The
  `tenant_scope` middleware opens a transaction per request and sets
  `app.scope_id`; bearer and inbound-webhook paths set the same scope.
- `starter_api_tokens` is outside RLS for the same authentication reason.
- Rust installs signed incoming webhooks (`starter_webhook_inbox`); the
  outgoing endpoint/delivery tables are Go-only. Rust outgoing delivery is an
  owner decision pending, not a silently accepted reduction.
- `tests/rls.rs` proves reads and cross-tenant writes. It uses a non-owner
  probe when the test connection bypasses RLS, and the connection itself when
  it is subject to `FORCE ROW LEVEL SECURITY`.

SQLite and MySQL have no RLS; they rely on the application predicates only.

## Verification

```sh
lps setup --target app          # runs the secure stage after migrations
lps verify --target app         # repeats the runtime gate, then the test suite
```

`lps verify` runs the generated tests with the migrator connection when
`.lps/migrate.env` exists, because the test harness creates its own database
copies. The runtime `.env` is still what the server uses, and the `secure`
check reads that exact DSN.

A direct probe with the application role, without ORM filters, must return only
the active tenant:

```sql
select count(*) from starter_documents;                 -- 0 with no tenant set
begin;
set local app.organization_id = '1';
insert into starter_documents (organization_id, ...) values (2, ...); -- must fail
rollback;
```

## S3-backed private storage

Tenancy activation inventories an S3 disk by running the generated
application's `starter:storage:inventory` command with the disk and credentials
from `.env`. The Go app compares the listed keys with `starter_documents.path`;
the Rust app uses `starter_documents.object_key`. The command reports both
objects without a document row (`unowned`) and document rows whose object is
absent (`missing`), plus `complete`, `generated_at` and the full object list.
For PostgreSQL and MySQL the CLI recomputes both lists from the authoritative
document keys in `.lps/migrate.env`, so RLS cannot hide rows; without that
connection the preflight fails closed. For an offline review, pass
`--storage-inventory <file>` produced by `scripts/s3-inventory.sh`; it must
carry the same completeness and freshness evidence, and both discrepancies
block activation. See `docs/upgrades/tenancy-activation.md` for the inventory
and assignment procedure. Local `scopes/0` files are counted by the preflight;
an unreadable directory is an error, never an empty result.
