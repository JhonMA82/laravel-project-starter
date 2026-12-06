---
name: studio-admin-tenancy
description: "Use when changing organizations, memberships, invitations, the active tenant, or any query that must be scoped to an organization in this Go Studio Admin application."
---

# Studio Admin tenancy (Go)

## Active tenant

- `TenantMiddleware` runs on the web group after authentication. It reads `starter.organization_id` from the session, verifies the membership and stores the id in the request context.
- `starter.TenantID(ctx)` is the only source of the active organization inside handlers and services.
- The shell props `_starter.tenant` and `_starter.organizations` come from `starter.OrganizationsFor` and `starter.ActiveOrganization`.
- `TenancyEnabled()` comes from `STARTER_PROFILE`/`STARTER_TENANCY`; the Admin profile returns false and the organization routes 404.

## Scoping rules

Every organization-owned query filters by `organization_id`:

- `starter_documents`, `starter_notifications`, `audit_events`.
- A foreign row must return 404, not 403, so it does not reveal existence.
- Write the negative test: user B cannot download or list user A's organization data.

Membership roles:

- `owner` and `admin` get `organization.manage`, `documents.manage`, `audit.read`, `roles.manage`.
- `member` gets `organizations.read`, `documents.read`, `notifications.read`.
- Global RBAC still applies; `EffectivePermissions` merges both.

## PostgreSQL row-level security

- Migration `0006_01_01_000000_add_postgres_row_level_security` enables `FORCE ROW LEVEL SECURITY` on `starter_documents` and `starter_notifications`, and scopes `audit_events` reads while keeping inserts open. Forward-only `0007_01_01_000000_extend_enterprise_row_level_security` extends the same policy to `starter_approvals`, `starter_exports`, `starter_webhook_inbox`, `starter_webhook_endpoints` and `starter_webhook_deliveries`, so existing apps get it on update. `starter_api_tokens` stays application-scoped because bearer and webhook requests must resolve the token before the organization is known.
- `tenant.WithDBTenant` covers web requests, bearer API calls, the export job and the webhook delivery job.
- `tenant.WithDBTenant` sets `app.organization_id` with `SET LOCAL` inside a transaction; scope 0 is the global scope and runs without opening one.
- Connect the app with a non-superuser role: PostgreSQL superusers bypass RLS. `TestPostgresRowLevelSecurityIsolatesTenantTables` proves the boundary with a temporary non-owner role.

## Invitations

- `POST /organizations/{organization}/invitations` hashes the token before storing it and flashes the one-time link.
- `GET /invitations/{token}` requires the signed-in email to match the invitation; `POST` creates the membership and marks the invitation accepted.
- Tokens expire after seven days and cannot be reused.

## Tests

`tests/feature/tenancy_test.go` covers document isolation, audit isolation, settings membership, organization switching and invitation email matching. Run it with `go test ./tests/...`.
