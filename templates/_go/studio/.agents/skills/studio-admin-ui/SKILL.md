---
name: studio-admin-ui
description: "Use when building or editing a Studio Admin screen: layout, sidebar, tables, forms, dialogs, themes or accessibility. Points at the real components and tokens in this repository."
---

# Studio Admin UI

## Shell and navigation

- `resources/js/layouts/app-shell.tsx` renders the sidebar, breadcrumbs, command palette (Ctrl/Cmd K), organization switcher, notification menu and user menu.
- Navigation comes from `_starter.navigation`; the Go backend decides which items a user may see. Icons map in `app-shell.tsx` (`dashboard`, `users`, `roles`, `files`, `organizations`, `settings`, `notifications`).
- `resources/js/pages/Starter/` pages use `AppShell`, `PageContainer`, `PageHeader` and the components from `@/components/enterprise`.

## Components

- Tables: `DataTable`, `DataTableToolbar`, `DataTableFilters`, `DataTablePagination`.
- Forms: `ResourceForm`, `FormSection`, `FormField`, `FormErrors`, `MultiSelect`, `SearchInput`.
- Feedback: `ConfirmDialog`, `StatusBadge`, `EmptyState`, `ActivityTimeline`, `StatsCard`.
- Uploads: `FileUploader` from `@/components/enterprise` plus `UploadDocument` in `@/components/resources/documents`.
- Primitives under `@/components/ui/` are shadcn/ui. Reuse them; do not add a second design system.

## Rules

- Use the existing CSS variables and Tailwind classes. Never hard-code a palette.
- Light, dark and system themes must work; the root element switches the `dark` class.
- Every interactive control needs a label, visible focus and keyboard access.
- Keep empty, loading, error and success states; do not render a blank table.
- Mobile: the sidebar collapses into a sheet; test at 375 px.
- Run `npm run types:check`, `npm run check` and `npm run build` before finishing.
