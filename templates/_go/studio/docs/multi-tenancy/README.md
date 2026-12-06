# Multi-tenancy (Go Studio)

`starter.TenantMiddleware` resolves the active organization from the session,
revalidates membership and stores it in the request context. Bearer API requests
resolve it from the token. Every scoped query also carries an explicit
`organization_id` predicate.

## PostgreSQL row-level security

PostgreSQL adds a database boundary on top of the application predicates:

- `starter_documents`, `starter_notifications`, `starter_approvals`,
  `starter_exports`, `starter_webhook_inbox`, `starter_webhook_endpoints` and
  `starter_webhook_deliveries` use one `tenant_isolation` policy for reads and
  writes.
- `audit_events` scopes reads to the active organization but keeps inserts open,
  because organization creation, switching and platform actions audit an
  organization other than the active one. The table stays append-only.
- `starter_api_tokens` stays outside RLS: bearer and webhook requests must look
  up the token before the organization is known. The unguessable token hash
  scopes that lookup and only supplies the tenant for the queries that follow.
- The active organization travels in the `app.organization_id` setting.
  `tenant.WithDBTenant` opens a transaction, sets it with `SET LOCAL`, and runs
  web requests, bearer API calls, the export job and the webhook delivery job
  inside it. Pooled connections never keep the setting.
- The tables use `FORCE ROW LEVEL SECURITY`, so the table owner is subject to the
  policies too.

Connect the application with a non-superuser role: PostgreSQL superusers always
bypass row-level security. SQLite and MySQL have no RLS and rely on the
application predicates alone.

The tests prove the boundary with a temporary non-owner role:
`TestPostgresRowLevelSecurityIsolatesTenantTables`.
