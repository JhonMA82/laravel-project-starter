---
name: multi-tenancy
description: Implement and verify organization isolation across queries, actions, files, jobs, exports and caches. Use for SaaS/Enterprise tenant work; Admin is single-organization.
---

# Multi-tenancy

## Scope contract

- The active organization lives in the session and is resolved server-side.
- `scope.query(table)` is mandatory for tenant-owned tables; filters never replace it.
- Shared props expose only organizations the user belongs to.
- Switching organization re-authorizes before the next read.
- Jobs, workflows and exports persist the authorized tenant context; a worker never trusts ambient
  session data.

## Checklist for a new tenant-owned feature

1. Add `scope_id` with an index (and a composite key for relations).
2. Scope reads, writes, deletes, relations, aggregates and exports.
3. Scope file paths (`organizations/<id>/...`) and private downloads.
4. Scope cache keys and notification channels.
5. Scope bulk actions and quota checks in a transaction.
6. Add negative tests with a second organization's id.

## Negative tests

- Read/write/delete of another tenant's id.
- Cross-tenant relation attach or lookup.
- Manipulated `organization_id` in a form or URL.
- Suspended organization access.
- Revoked membership after session start.
- File download from another tenant.
- Quota race with two concurrent creations.
- Export/job for a tenant the worker no longer has access to.

## PostgreSQL row-level security

- Migration `0008_01_01_000000_add_postgres_row_level_security` protects every table with a
  `scope_id` column with `FORCE ROW LEVEL SECURITY`. `audit_events` scopes reads and keeps inserts
  open; `starter_api_tokens` stays outside because auth resolves the token before the tenant.
- `tenant_scope` wraps each authenticated web request in a transaction and sets `app.scope_id`
  with `set_config(..., true)`. Bearer API calls and the inbound webhook transaction call
  `tenancy::set_database_scope` themselves.
- Generated resource migrations call `tenancy::protect_postgres(tx, "table")`.
- RLS is a second defense: keep `scope.query` on every tenant-owned table and keep the negative
  tests. `tests/rls.rs` proves cross-tenant reads and writes with a non-owner role.

## Rules

- Do not rely on frontend filters or hidden fields.
- Admin profile: tenancy disabled; do not add a tenant column there.
- Platform operators may cross tenants only through an explicit platform permission.
- Migrations add tenant columns forward; backfill before enforcing non-null.

## Acceptance

- The negative suite passes for every tenant-owned resource.
- A worker resumes with the recorded authorized scope.
- Switching organization changes visible records without a full reload error.

## References

`docs/multi-tenancy/README.md` · `src/starter/tenancy.rs` · `src/starter/tenancy/organization.rs`
