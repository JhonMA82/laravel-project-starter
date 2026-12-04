---
name: studio-admin-generators
description: "Use when generating a Studio Admin page with the native Go command, or when extending the generator to create more artifacts."
---

# Studio Admin generators (Go)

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

## Rules for new generators

- Use `config.Root()` and write under the generated app; never the starter repository.
- Patch unique anchors and fail when an anchor is missing or duplicated.
- Refuse to overwrite user files unless the command has an explicit force flag.
- Keep generated code compiling: run `go build ./...`, `go test ./...`, `npm run types:check` and `npm run build`.
- A generated page is not complete until it has a route, a navigation entry and a feature test.
