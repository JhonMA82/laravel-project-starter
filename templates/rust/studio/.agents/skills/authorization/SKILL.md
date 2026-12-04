---
name: authorization
description: Enforce authorization with Laravel Rust policies, persistent grants and tenant scope. Use when adding a permission, route, policy or role check; frontend gates are never the control.
---

# Authorization

## Model

- Grants persist in Spatie tables (`roles`, `permissions`, `role_has_permissions`, `model_has_roles`, `model_has_permissions`) and are resolved by `src/starter/access.rs`. The package owns the schema and `Registrar<TeamRole>`; global scope uses team id 0, organization scope uses the organization id.
- Routes under the authenticated group call policy checks in the handler.
- Tenant scope is resolved by `src/starter/tenancy.rs` before any table access.
- `*` means all permissions for platform operators; do not grant it casually.
- Protected roles cannot be edited or deleted through the API.

## Add a permission

1. Choose a stable action key (`resource.read`, `resource.write`, `resource.delete`, or a domain
   action).
2. Enforce it in the Rust handler/policy before reading or mutating.
3. Add it to the resource/permission catalogue so the role editor lists it.
4. Negative test: a user without the permission receives 403, not an empty page.
5. Use `PermissionGate` only to hide UI affordances; keep the server check.

## Rules

- Never trust `organization_id`, role ids or permission names from the client.
- Re-check permission after switching organization.
- Bulk actions check every target, not only the selection count.
- Revoked access takes effect on the next request; sessions are invalidated where applicable.
- `Root`/platform checks remain explicit; do not infer them from a role name.

## Acceptance

- Unit/integration test for granted and denied paths.
- Cross-tenant id returns 403/404 without leaking existence.
- A role edit cannot grant a permission the actor does not hold, unless the actor is platform staff.
- Frontend hides the action only after the server rule exists.

## References

`docs/authorization/README.md` · `src/starter/access.rs` · `src/starter/tenancy.rs`
