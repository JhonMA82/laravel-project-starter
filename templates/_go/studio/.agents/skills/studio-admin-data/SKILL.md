---
name: studio-admin-data
description: "Use when adding a table, filter, form, CRUD action or audit trail to Studio Admin. Describes the server-side pagination, validation and authorization patterns used by the Go backend."
---

# Studio Admin data patterns

## Lists

- Query with `db.Table(...)` or `model.Query[T]()`.
- Read page and filters from `r.URL.Query()`; cap the page size (25 for users, 20 for documents).
- Count before paginating and pass `total`, `page`, `per_page`.
- Build search with `WhereGroup(...).WhereLike(...)`; never concatenate SQL.
- Map rows to the exact JSON shape the page expects.

## Forms

- `r.Bind[T]()` for JSON and form posts. Return `web.Invalid(field, message)` for a single field or `web.Fail(err)` for a validation error.
- Copy only the allowed fields into `db.Values`; never bind a form directly onto a model and update every column.
- After a successful mutation set `starter.Flash(r, "…")` and return `web.Back()`.
- Wrap multi-table writes in `db.Transaction`.

## Authorization

- Call `starter.Require(r, user.ID, "permission")` at the top of every mutation.
- Filter by `user_id` when the resource is personal (`documents`), and return 404 rather than leaking existence.
- The permission catalog is `starter.AllowedPermissions`.

## Audit

- `starter.Audit(r, actor.ID, action, resource, resourceID, outcome, changes)` after the write.
- The audit page reads `audit_events`; filters are `q`, `action`, `resource`, `actor`, `outcome`, `resource_id`.
- Never put passwords, tokens or file contents in `changes`.
