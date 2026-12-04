---
name: starter-template-integration
description: "Use when adding or updating a visual template in Laravel Project Starter: audit the source, keep licenses, migrate pages to Inertia, wire Go and Rust backends, register the catalog entry and prove it in a browser."
---

# Integrate a template

## 1. Audit

- Pin the upstream repository and commit.
- Read the license and record it in `licenses/` and `docs/research/upstream-provenance.md`.
- Inventory pages, components, dependencies, fonts and images.
- Separate reusable primitives from framework-specific routing (Next/TanStack) and remove the parallel server.

## 2. Adapt

- Put shared frontend assets in the template tree (`templates/<backend>/studio/resources/js`).
- Use Inertia `Link`, `router` and `useForm`; no server actions, loaders or per-screen REST.
- Keep the design tokens and shadcn/ui primitives; do not invent a second system.
- Wire authentication, authorization, shared props and server pagination to the real backend.
- Keep demo data visibly separated from functional dashboards.

## 3. Backends

- Go: handlers under `starter/`, routes in `routes/web.go`, shared props in `starter.Share`.
- Rust: modules under `src/starter/`, routes in `src/starter/mod.rs`, props in the middleware.
- Add migrations and feature tests for every persistent page.

## 4. Catalog and verification

- Add the template to `catalog/templates.yaml` and its supported combinations to `catalog/compatibility.yaml`.
- Run the generated app on each supported backend and database.
- Capture light/dark, desktop/mobile screenshots with Playwright when a browser is available; otherwise record it as unverified.
- A template is not done when only its appearance matches.

## Files

`templates/<backend>/studio/`, `catalog/templates.yaml`, `catalog/compatibility.yaml`, `docs/research/studio-admin-inventory.md`, `docs/research/upstream-provenance.md`.
