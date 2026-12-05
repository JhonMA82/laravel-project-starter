---
name: studio-admin-generators
description: "Use when generating a Studio Admin page, resource, module or dashboard with the native Go commands."
---

# Studio Admin generators (Go)

## make-resource

```sh
go run . starter:make-resource Supplier --fields "name:string,email:email,active:boolean"
npm run build
go run . migrate
```

- Generates model, migration (registered in `migrations.All`), handler CRUD, Inertia page, route, navigation entry, generated permission and a feature test.
- Supported field types: `string`, `email`, `text`, `integer`, `decimal`, `boolean`, `date`, `datetime`, `uuid`, `json`, `enum(a|b)`.
- The generated permission is `resources.<table>.manage`; it is appended to `GeneratedPermissions`, added to the admin seed and to organization owner/admin effective permissions.
- `--module` prefixes the table and route; `--dry-run`, `--force`.

## make-page

```sh
go run . starter:make-page Reports
npm run build
```

- Creates `starter/<name>.go` with `Show<Name>` rendering `Starter/<Name>`.
- Creates `resources/js/pages/Starter/<Name>.tsx` using `AppShell`, `PageContainer`, `PageHeader` and `EmptyState`.
- Inserts `route.Get("/<kebab>", starter.Show<Name>)` after the components route.
- Inserts a navigation entry after `// starter:pages` in `starter/starter.go`.
- Refuses to overwrite unless `--force`; `--dry-run` prints the plan.

## make-module

```sh
go run . starter:make-module Procurement
go run . starter:make-resource Supplier --module procurement
npm run build
go run . migrate
```

- Creates the module landing page at `/<module>`, its `Show<Name>` handler, page, navigation entry, permission `modules.<module>.view` and a feature test.
- The page states the exact `make-resource --module <module>` command that fills the module.
- The navigation entry is permission-gated, so hidden entries never point at a route the user cannot open.

## make-dashboard

```sh
go run . starter:make-dashboard Operations --tables users:global,starter_documents:organization_id
npm run build
```

- Creates `/dashboards/<kebab>`, a handler that counts real rows, a `DashboardGrid` of `StatsCard`, navigation, permission `dashboards.<kebab>.view` and a feature test.
- `--tables` is required. Each entry is `table`, `table:<column>` or `table:global`; `--tenant-column` sets the default column for entries without one.
- With a `saas` or `enterprise` profile every table must be scoped or marked `:global`; the command refuses otherwise, because an unscoped count leaks volume between organizations.
- Counts use `db.Table(...).Count(r)`, so they reflect the live database, not fixtures.

## Rules for new generators

- Use `config.Root()` and write under the generated app; never the starter repository.
- Patch unique anchors and fail when an anchor is missing or duplicated.
- Refuse to overwrite user files unless the command has an explicit force flag.
- Keep generated code compiling: run `go build ./...`, `go test ./...`, `npm run types:check` and `npm run build`.
- A generated page is not complete until it has a route, a navigation entry and a feature test.
- Run `npm run build` before the generated feature test: the Inertia page must be in the Vite manifest.
