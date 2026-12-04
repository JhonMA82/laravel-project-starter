# Creator architecture

`lps` composes, it does not run as a framework at runtime.

```text
Request -> Catalog.Normalize -> Catalog.Resolve -> Compose.Build -> Compose.Apply -> setup/verify/dev
```

## Components

| Component | Package | Responsibility |
| --- | --- | --- |
| CLI | `internal/cli` | Cobra commands, wizard, JSON envelopes, exit codes |
| Catalog | `internal/catalog` | Loads `catalog/*.yaml`; validates requests and compatibility |
| Composer | `internal/compose` | Plans files, typed patches, env and `starter.json`; publishes atomically |
| Assets | `assets.go` | Embeds `templates/`, `catalog/` and `profiles/examples` |
| Doctor | `internal/doctor` | Detects tools, target files, database reachability |
| Verify | `internal/cli/verify.go` | Runs the generated app's real checks |
| Dev | `internal/cli/dev.go` | Starts the app, waits for `/up`, opens the browser |

## Why embedded trees

The official skeleton is copied into `templates/<backend>/clean` at homologation time. Generation is deterministic, works offline, and does not depend on the user's Laravel CLI version. `upstream/upstream.lock` and the research docs record the pinned revision.

## Composition rules

- The clean tree is copied first.
- The Studio overlay is part of the same tree; profile features are patched into `Cargo.toml` (Rust) or expressed by the Go capability modules.
- Patches are typed (`cargo`, `package-json`, `go-driver`, `env`). A missing or duplicated anchor fails the generation.
- The target is written in a temporary directory in its parent and renamed into place. An existing target is never overwritten.
- `starter.json` records versions, profile, capabilities, database, locale, theme, managed file hashes and provenance. It contains no secrets.
- `.env` is generated with a random `APP_KEY` and mode `0600`.

## Extending

- New template: `starter-template-integration`.
- New package: `starter-package-integration`.
- New upstream version: `starter-upstream-sync`.
- New verification: `starter-verification`.
- New skill: `starter-skill-authoring`.
