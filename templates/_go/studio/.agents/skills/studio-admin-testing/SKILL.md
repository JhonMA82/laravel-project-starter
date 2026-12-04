---
name: studio-admin-testing
description: "Use when testing a Studio Admin change. Lists the Go feature tests, the frontend checks and the browser checks that must pass."
---

# Studio Admin testing

## Backend

```sh
go test ./...
```

Feature tests use `tests.New(t)` (a `laraveltest.Client`) and `client.ActingAs(&user)`. Cover, at minimum:

- a guest is redirected from `/dashboard` to `/login`;
- a user without the permission gets 403 on the admin route;
- a user with the permission gets 200 and the expected Inertia component;
- a mutation writes the row and the audit event.

Helpers live in `tests/feature/starter_test.go`. Do not assert only that a page returns 200: assert the component and one meaningful prop.

## Frontend

```sh
npm run types:check
npm run check
npm run build
```

## Browser

```sh
npm run test:e2e
```

The Playwright specs under `tests/e2e/` cover login, account, preferences and the visual shell. A new page needs at least one happy path and one denied path.

## Before finishing

Run `lps verify --target .` in the generated application. It runs the Go build/tests and the frontend typecheck/build.
