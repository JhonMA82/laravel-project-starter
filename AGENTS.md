# AGENTS.md — Laravel Project Starter

This repository creates standalone Laravel Go and Laravel Rust applications. Read `README.md`, `02-DOCS/wiki/sdd/plans/universal-creator.md` and the relevant skill before changing a contract.

## Layout

- `cmd/lps/`, `internal/` — the Go creator.
- `catalog/` — frameworks, databases, templates, profiles, capabilities, compatibility.
- `templates/_go/clean`, `templates/_go/studio` — Go trees.
- `templates/rust/clean`, `templates/rust/studio` — Rust trees.
- `profiles/examples` — optional Studio gallery overlay.
- `docs/research` — upstream audit and provenance.
- `02-DOCS/wiki/sdd` — spec, plan, tasks, analysis, progress.

## Rules

- Creation must stay deterministic and offline: templates are embedded; no network at composition time.
- A new capability is added only with a migration, a server-side authorization check, a test and a matching skill.
- Never claim a combination is supported without a command that proves it in `catalog/compatibility.yaml`.
- Do not copy Rust layout into Go or vice versa. Respect the native conventions.
- Generated apps must be verified in a directory outside this repository.
- Do not use default administrator passwords; `STARTER_ADMIN_*` is required.
- Preserve the Git history and the Studio Admin licenses.

## Commands

```sh
go build ./...
go test ./...
gofmt -w cmd internal
go vet ./...
go run ./cmd/lps new demo --backend go --template studio-admin --profile admin --database sqlite --target /tmp/demo --yes --no-start
go run ./cmd/lps setup --target /tmp/demo
go run ./cmd/lps verify --target /tmp/demo
go run ./cmd/legacy-check --root .
```

## Skills

- `starter-template-integration` — add or update a visual template.
- `starter-package-integration` — adopt a Laravel/Spatie package with evidence.
- `starter-upstream-sync` — move a pinned framework version.
- `starter-verification` — prove a generated combination.
- `starter-skill-authoring` — write a skill that matches the code.
