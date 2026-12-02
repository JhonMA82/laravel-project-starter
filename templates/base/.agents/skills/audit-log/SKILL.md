---
name: audit-log
description: Record and read domain mutations with actor, tenant scope and redaction. Use when adding an audited action or changing the audit screen; never log secrets or full request bodies.
---

# Audit log

## Contract

- `starter_audit_events` stores actor, action, resource, resource id, result, tenant and timestamp.
- A successful mutation writes its event in the same transaction as the change.
- Denied or failed operations may write a `denied`/`failed` result only when the actor is known.
- Sensitive fields are redacted before persistence; passwords, tokens and file contents never enter
  the event payload.
- Reads and exports require `audit.read`; tenant-scoped users see only their organization.

## Add an audited action

```rust
audit::record(&scope, &user, "supplier.updated", "supplier", Some(id), "applied", json!({
    "changed": ["name", "status"],
})).await?;
```

Use the helper already present in `src/starter/audit.rs`; do not insert raw SQL from a handler.
Redact values with the existing policy rather than dropping the whole event.

## UI

`resources/js/pages/Starter/Audit.tsx` filters by search, action, resource, actor and result, and
exports CSV. Keep filters server-side. Do not expose event payloads to users without `audit.read`.

## Acceptance

- Create/update/delete of an audited resource produces exactly one event.
- A cross-tenant read returns no event from the other organization.
- Secrets never appear in the JSON payload, CSV or tests.
- Export respects the same filters and permissions as the screen.

## References

`docs/authorization/README.md` · `src/starter/audit.rs` · `tests/e2e/operations.spec.ts`
