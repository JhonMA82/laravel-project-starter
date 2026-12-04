---
name: studio-admin-architecture
description: "Use when adding or changing a Studio Admin page, route, permission or shared prop in this Laravel Go application. Explains the Go package layout, the Inertia shared shell and how to wire a feature end to end."
---

# Studio Admin architecture (Laravel Go)

## Layout

- `bootstrap/app.go` — middleware, routes, database driver, Inertia `Share`.
- `routes/web.go` — every authenticated route. Guest routes are registered before the `auth.Authenticate` group.
- `starter/` — the application foundation. One file per capability: `account.go`, `access.go`, `audit.go`, `notifications.go`, `documents.go`, `preferences.go`, `tokens.go`, `dashboard.go`, `seed.go`.
- `models/` — plain structs; `TableName()` maps a model to a non-conventional table.
- `database/migrations/` — migrations in `All`; every new table, column or index goes through a migration.
- `resources/js/pages/Starter/` — Inertia pages. The component name is the path without `resources/js/pages/` and without `.tsx`.
- `resources/js/layouts/app-shell.tsx` — sidebar, header, command palette, organization switcher and user menu.

## Shared props

`starter.Share` runs for every Inertia page and sets:

- `name` — `APP_NAME`.
- `status` — the flashed message.
- `_starter` — `user`, `permissions`, `tenant`, `organizations`, `navigation`, `appearance`, `unread_notifications` for GET/HEAD requests from an active user.

Pages read it through `useStarter()` and `usePage()`. Do not add a second shell prop.

## Adding a page

1. Add the handler to `starter/` returning `inertia.Render("Starter/Name", inertia.Props{...})`.
2. Register the route in `routes/web.go` inside the `auth.Authenticate` group.
3. Add the navigation item in `starter.navigation` only when the permission allows it.
4. Add the page under `resources/js/pages/Starter/`.
5. Add a feature test under `tests/feature/` that asserts the component and the authorization boundary.
6. Run `go test ./...`, `npm run types:check` and `npm run build`.

## Permissions

- `starter.Can(r, userID, permission)` is the only authorization check.
- `starter.Require(r, userID, permission)` returns a 403 before the handler touches data.
- The UI hiding a link is never authorization. Every mutation calls `Require` again.
- The permission catalog lives in `starter.AllowedPermissions`; the seed creates `super-admin` (`*`) and `admin`.

## Auditing

Call `starter.Audit(ctx, actorID, action, resource, resourceID, outcome, changes)` after a successful sensitive mutation. Do not record secrets or full request bodies.
