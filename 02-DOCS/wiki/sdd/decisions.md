# SDD decisions (append-only)

| Date | Slug | Decision | Why |
| --- | --- | --- | --- |
| 2026-12-02 | v1-consolidation | Decompose the brief into sub-specs; implement Upstream Sync first. | Independent subsystems; spec gate requires a checkable contract. |
| 2026-12-02 | v1-consolidation | Keep tracked upstream refs unchanged. | Laravel Rust 0.1.4 is the latest published crate; no compatible update exists. |
| 2026-12-02 | upstream-sync | Upstream tooling lives in the repository root, not `templates/base`. | Generated applications must not inherit it. |
| 2026-12-02 | upstream-sync | Compare bytes and normalized snapshots, never decode text. | Studio Admin ships binary and Unicode assets; decoding risks silent corruption. |
