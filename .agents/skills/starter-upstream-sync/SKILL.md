---
name: starter-upstream-sync
description: "Use when Laravel Go, Laravel Rust, the Laravel CLI, Inertia, Studio Admin or a dependency publishes a new version. Audits the diff, updates the pinned tree and re-runs the generated-app matrix."
---

# Upstream sync

## Read first

- `upstream/upstream.lock` — accepted revisions.
- `upstream/sources.toml`, `upstream/mappings.toml`.
- `docs/research/upstream-audit.md` and `docs/research/upstream-provenance.md`.

## Procedure

1. `python starter.py upstream check` — read-only; a newer version is not accepted.
2. `python starter.py upstream plan --source <id>` — inspect safe/preserve/adapted/conflict.
3. Regenerate an official skeleton with `laravel new probe-<backend> --<backend>` in a temporary directory.
4. Diff the official skeleton against `templates/<backend>/clean` and the studio overlay.
5. Update the tree, its `go.mod.tmpl`/`Cargo.toml`, lockfiles and provenance. Do not hand-edit `Cargo.lock`.
6. Run `lps new` + `lps setup` + `lps verify` for every affected matrix row.
7. Advance `upstream/upstream.lock` only with the code and evidence in the same commit.
8. Update the compatibility matrix and the final report.

## Rules

- Never publish a version combination that did not pass the matrix.
- Never overwrite a generated application.
- A license change or a major API break blocks until a human decision.
- Go and Rust are homologated separately; a Go package does not prove a Rust one.
