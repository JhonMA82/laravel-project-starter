---
name: data-tables
description: Build list screens with server-side search, sort, filters, pagination, selection and export. Use for administrative indexes; not for small client-only lists.
---

# Data tables

## Components

`resources/js/components/data-tables/data-table.tsx` exports:

`DataTable`, `DataTableToolbar`, `DataTablePagination`, `DataTableFilters`, `FilterBuilder`,
`DataTableColumnVisibility`, `DataTableBulkActions`, `DataTableExport`, `TableColumn`, `TableSort`.

Use them through `@/components/enterprise` (compatibility barrel) or the direct module.

## Contract

- The server owns query, filtering, sorting and pagination. A page sends only the current query.
- Row identity is stable (`getId`); selection is an array of ids, not row objects.
- Column `render` returns a node; `name` is the visible header.
- Empty state is explicit and translated.
- Export links carry the same filters as the table.
- Destructive bulk actions require `ConfirmDialog` and a server-side permission check.

## Server handler

```rust
#[laravel::query]
struct IndexQuery { page: Option<u32>, search: Option<String>, sort: Option<String>, status: Option<String> }
```

Scope first, then filter, then order and paginate. Never send an unbounded collection to the client.
Return typed rows and page counts; do not compute totals in React.

## Accessibility

- Sortable headers expose `aria-sort`.
- Selection checkboxes have row labels.
- Pagination controls are disabled, not hidden, at the edges.
- Toolbar controls have an accessible name.

## Acceptance

- `npm run types:check` and `npm run build` pass.
- A browser test searches, sorts, filters and pages.
- A tenant cannot see another tenant's row.
- The empty state appears for a real empty result, not a fetch error.

## References

`docs/components/README.md` · `src/starter/resources.rs` · `tests/e2e/resources.spec.ts`
