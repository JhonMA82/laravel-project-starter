---
name: starter-package-integration
description: "Use when adopting a Laravel or Spatie package for the starter: verify the need, license, version, compatibility with Laravel Go/Rust, migrations, registration, security and tests. Reject invented packages."
---

# Integrate a package

## Before installing

1. Name the real need and the native Laravel alternative.
2. Verify the package exists: GitHub repository, release tag, license, `go.mod` or `Cargo.toml`.
3. Read the declared framework requirement. A package that targets an older Laravel minor needs a compile test before it can be promised.
4. Check the API, migrations, registration mechanism (`Packages` in Go, `ApplicationBuilder` in Rust), configuration and transitive dependencies.
5. Record the result in `docs/research/spatie-package-audit.md` or the relevant matrix.

## Integrate

- Add the dependency and register the package explicitly.
- Add its migrations through the application's migration list.
- Wire services, routes, policies, permissions and UI to the real package API.
- Remove the equivalent custom implementation only after the package passes the same tests; do not keep two sources of truth.
- Add a negative test for authorization and tenant isolation when the package touches either.

## Prove

```sh
go build ./... && go test ./...
cargo check --locked && cargo test --locked
npm run types:check && npm run build
```

Record the version and the evidence in the catalog. If the package cannot be verified, mark the combination `unverified` or `unsupported`; never simulate it.

## Starter-specific rule

The existing RBAC, audit and document implementations are verified. A Spatie adoption is a schema/UI migration, not a dependency swap: plan it as its own task with data migration and tests.
