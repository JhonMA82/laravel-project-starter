# SDD decisions

- 2026-12-04: Compose from embedded, version-pinned full trees instead of invoking `laravel new` at generation time. It makes generation deterministic, offline and independent of the user's Laravel CLI.
- 2026-12-04: Keep Laravel Rust at 0.1.4 for this release; record 0.2.0 as the next homologation.
- 2026-12-04: Ship Go Studio Admin only; Go SaaS/Enterprise are refused by the catalog rather than simulated.
- 2026-12-04: Keep the verified custom RBAC/audit/documents; Spatie adoption is a separate migration, not a dependency swap.
- 2026-12-04: No default administrator password; `STARTER_ADMIN_*` is mandatory.
- 2026-12-04: A combination is `verified` only with an executed command; PostgreSQL, MySQL, Windows/macOS and visual screenshots are recorded as unverified.
