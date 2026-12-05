# Shared Studio Admin frontend

`templates/_shared/studio` is the canonical source for the Studio Admin React
frontend that both backends render through Inertia.

- Shared: components, layouts, hooks, libs, design tokens, CSS, Studio pages and
  the i18n dictionary.
- Go overlay: `templates/_go/studio` keeps the Go-specific `Auth.tsx` and pages
  whose props differ (`Enterprise.tsx`, `OrganizationSettings.tsx`).
- Rust overlay: `templates/rust/studio` keeps `Customer.tsx`, the generated
  resource pages and the Rust-specific `Auth.tsx`, `Enterprise.tsx` and
  `OrganizationSettings.tsx`.

Composition is deterministic: `lps new` copies `templates/_shared/studio` first
and then the backend tree, so a backend file overrides a shared file with the same
path. `TestStudioUsesSharedFrontendWithBackendOverlays` asserts that a shared file
has the same hash in both backends and that a backend-specific file differs.

Rules:

1. A frontend change used by both backends goes in `templates/_shared/studio`.
2. A backend-only change stays in that backend tree and is named in this page.
3. Do not copy a shared file back into a backend tree; extend the shared source
   or document the overlay here.
4. `upstream/mappings.toml` points Studio Admin UI mappings at the shared tree, so
   `lps upstream plan` reports drift against the canonical copy.
