---
type: spec
title: Universal Laravel Go & Rust application creator
slug: universal-creator
status: approved-in-autopilot
approved_by: user commission "ejecuta integralmente este encargo"
date: 2026-12-04
branch: main
---

# Spec — Universal Laravel Go & Rust application creator

## Problem & why

Today the repository only creates Laravel Rust applications, through a Python scaffold, and it cannot create Laravel Go applications at all. A developer or agent who wants a new product must choose between maintaining that single-backend generator or rebuilding the same administrative foundation for Go by hand. Every new project repeats the same work: authentication, roles, audit, notifications, documents, tenancy, environment setup and UI shell.

The result is slow starts, inconsistent applications and agents that invent a different structure in every repository.

## Cost of not building it

- The repository remains a Rust-only starter, so the Laravel Go beta cannot be adopted without a parallel, drifting implementation.
- The Python scaffold keeps Python as a prerequisite, which contradicts the product promise of a standalone creator.
- Every new project pays again for the same capabilities, and every agent produces a different variant of the same admin panel.
- The Studio Admin work already paid for cannot be reused across backends.

## The cheapest alternative

Keep the current Rust starter and document a manual checklist for Laravel Go. That removes the creator work, but it does not remove the repeated setup, does not give agents a reliable structure and does not make the two backends share a design system. It also leaves the product unable to satisfy its own name.

## Goals

- A developer can create a working Laravel Go or Laravel Rust application with one command, interactively or non-interactively.
- The generated application contains a real, persistent administrative foundation appropriate to the selected profile, not a mock.
- The same Studio Admin experience is available on both backends.
- The creator works as a single executable: no Python, PHP, Composer or Node required to create a project.
- Agents receive skills and documentation that match the generated code, so their next change reuses the existing patterns.
- Every supported combination is proven by an executable check; unsupported combinations are blocked with an explanation.

## Non-goals / out of scope

- A public software development kit, template marketplace or third-party template import.
- Running the creator as a service, daemon or package registry replacement.
- Database-per-tenant tenancy; the first release supports shared-database tenancy only.
- SSO, billing, RAG and MCP modules in the first release; they must not be simulated.
- Automatic merging of upstream changes into already-generated applications.
- PHP or Composer anywhere in the runtime path.
- Publishing releases, renaming the remote repository or changing remote settings without explicit authorization.

## Users & context

- A developer starting a product who wants a working admin foundation in minutes.
- An AI agent asked to add a domain feature to a generated application, which must discover the existing conventions without reading the whole repository.
- A maintainer of this starter, who must add a new design or package without rewriting the creator core.

## What the user can do

- Run `lps` with no arguments to start an interactive wizard, or pass flags to run it non-interactively.
- Choose backend (Laravel Go or Laravel Rust), application name, destination, template (Clean or Studio Admin), database, profile and organizational model.
- Ask for a plan with `--dry-run`, machine-readable output with `--json`, and a diagnosis of the machine with `lps doctor`.
- Generate an application that starts with a documented command and, optionally, opens in the browser once it is actually ready.
- Add an already-homologated capability to an existing generated application through a reviewable plan, without regenerating the project.
- Read, in the generated repository, which capabilities are installed, which commands exist and which skills apply.

## What result they get

- A directory containing a complete Laravel Go or Laravel Rust application whose backend compiles, whose frontend builds, whose migrations apply and whose admin pages load with real database data.
- The generated app remains runnable after the creator is deleted or moved; it does not import the creator at runtime.
- A `starter.json` manifest and `AGENTS.md` that match the files actually present.
- A verification report that records which combinations were executed in the available environment and which were not.

## What it must respect

- Laravel Go 0.2.0 and Laravel Rust 0.1.4 are the homologated upstream versions until a new audit and verification pass moves them.
- Laravel's official mechanisms are the extension points: packages, routes, middleware, migrations, seeders, commands, events, jobs and config.
- Spatie packages are used when a verified Go or Rust package exists; otherwise the gap is documented and no package is invented.
- The existing Rust Admin Starter work, its Studio Admin UI and its Git history are preserved.
- Generated projects are standalone and never require the starter repository at runtime.
- The workspace lands changes on `main`; no branch or remote changes without authorization.
- Security, tenancy and authorization rules in the constitution are non-negotiable.

## How it proves it

- `go build ./...` and `go test ./...` for the creator.
- Generated-app checks per combination: backend build, migration, backend tests, frontend typecheck/build and an HTTP/Inertia assertion for the main pages.
- Negative checks: an unauthenticated request to an admin route is rejected; a tenant cannot read another tenant's row; an unsupported combination is refused by the catalog.
- A verification record under `docs/verification/` with the exact commands and results, including what could not be executed.
- The final report distinguishes implemented-and-verified, implemented-but-not-verified, unsupported-with-evidence and future work.

## Behaviour

- Main flow: `lps new inventory --backend go --template studio-admin --database postgres --profile saas --yes` validates the combination, resolves requirements, composes into a temporary directory, publishes atomically, configures the environment, provisions the database, migrates, builds and reports next steps.
- Interactive flow: the wizard asks only the dimensions that are still open, shows only compatible options, defaults to SQLite for admin and PostgreSQL for SaaS, and confirms before installing anything or opening the browser.
- Clean template: the generated app is the official Laravel skeleton for the chosen backend, with its official skills and no Studio Admin dependency.
- Studio Admin template: the application includes the admin shell, dashboard, authentication, account, users, roles/permissions, audit, notifications, documents, preferences and the capabilities required by the profile.
- Existing target directory: generation refuses to overwrite it and leaves it untouched.
- Interrupted generation: partial output stays in a temporary directory and the target is never published half-written.
- Unsupported combination: the command exits non-zero, prints the blocking reason and suggests a supported alternative.
- `doctor`: reports missing toolchains, versions, database reachability, ports and permissions with actionable messages; `--fix` installs only what the user authorized.
- `--json`: every command emits a stable machine-readable result with status, plan, changes and diagnostics.
- Generated application start: `lps dev` (or the documented native command) starts the backend, queue worker and frontend, waits for readiness and opens the browser only after `/up` and the frontend respond.

## Acceptance criteria

- Given a supported backend, template, database and profile, When `lps new ... --yes` runs, Then the target directory contains a standalone application and the command exits 0.
- Given the same input with `--dry-run`, When the command runs, Then it lists the files and steps it would perform and writes nothing.
- Given Laravel Go and SQLite, When the generated app is built, migrated and tested, Then the backend and frontend checks pass and the dashboard renders.
- Given Laravel Rust and SQLite, When the generated app is built, migrated and tested, Then the existing Studio Admin checks pass.
- Given an unauthenticated visitor, When they request an admin route, Then they are redirected to login and no protected data is rendered.
- Given a user without a permission, When they call the protected action, Then the backend rejects it regardless of the UI.
- Given two organizations, When a member of one requests the other's resource, Then the response is not found or forbidden and a negative test covers it.
- Given Studio Admin, When the app is opened in light and dark themes on desktop and mobile, Then the shell, navigation and core pages render without console errors.
- Given an unsupported combination, When `lps new` runs, Then it exits non-zero with the reason and does not create the target.
- Given a machine without Go/Rust/Node, When `lps doctor` runs, Then it reports exactly what is missing and whether the selected configuration needs it.
- Given a generated app, When the starter repository is removed from disk, Then the app still builds, migrates and runs.

## Points to clarify

- **suposición tomada** — Laravel Rust stays at 0.1.4 for this release because the existing Studio Admin is verified against it; the official 0.2.0 skeleton is recorded as the next upgrade. *Base:* `templates/base/Cargo.lock` and `docs/research/compatibility.md`. *Risk:* upstream fixes after 0.1.4 are not available until the upgrade.
- **suposición tomada** — Laravel Go Studio Admin starts with the profiles and capabilities that can be verified in this environment; Go combinations that cannot be proven are blocked instead of generated as mocks. *Base:* the constitution's no-placeholder rule.
- **decisión diferida** — Database-per-tenant, billing, SSO, RAG and MCP are future homologations.
- **área no formulable** — the exact Windows installer privilege model; no Windows machine is available in this environment, so it is documented as unverified rather than claimed.
