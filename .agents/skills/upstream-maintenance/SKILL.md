---
name: upstream-maintenance
description: Maintain Rust Admin Starter's incorporated upstream code (Laravel Rust skeleton, Studio Admin, official Agent Skills). Use when diagnosing provenance, checking published updates, planning a sync, resolving a conflict, or changing upstream/ manifests. Not for generated applications and not for ordinary dependency upgrades.
---

# Upstream maintenance

## When to use

- A Laravel Rust, Studio Admin or Agent Skills release needs evaluation.
- A file under `templates/base` or `profiles/examples` must be traced to its upstream origin.
- `upstream check` reports an update or `upstream plan` reports a conflict.
- A new upstream file is incorporated and needs a mapping.

Do **not** use this skill inside a generated application. Generated apps update Laravel Rust with
the official framework tooling; they do not contain this subsystem.

## Read first

- `docs/upstream/README.md` — manifest, commands and conflict procedure.
- `upstream/sources.toml` — categories, tracked refs, licenses, strategies.
- `upstream/mappings.toml` — which upstream paths map to which local paths.
- `upstream/upstream.lock` — accepted revisions; never hand-edit without the matching code.
- `docs/research/upstream-provenance.md` — human-readable source record.

## Workflow

1. `python starter.py upstream check` — read-only. Do not treat a newer version as accepted.
2. `python starter.py upstream plan --source <id>` — inspect `safe`, `preserve`, `adapted`,
   `conflict`, `blocked`, `manual`, `reference`.
3. For a safe-only change: `python starter.py upstream sync --apply`; the lock advances only on a
   clean result. For any conflict, resolve the local file first and re-plan.
4. `python starter.py upstream verify --group tests`.
5. Update `docs/upstream/README.md` and `docs/research/upstream-provenance.md` when a revision is
   accepted. Commit code + lock together.

## Conventions

- Compare bytes; never decode a file to text before writing it.
- `own` and `generated` mappings are immutable for the synchronizer.
- A license change blocks; do not accept it without a human decision.
- Studio Admin components are `adapted`: an upstream change produces review work, not an automatic
  overwrite. Next.js/TanStack routing is never copied.
- Category A updates stay in Cargo/npm. `sync` must not resurrect a removed Cargo feature.
- The lock records immutable commits (git) or exact versions (crate/npm).

## Verified commands

```sh
python starter.py upstream status --json
python starter.py upstream check
python starter.py upstream plan --source laravel-skeleton
python starter.py upstream sync --dry-run
python starter.py upstream verify --group tests
python -m unittest discover -s tests/upstream -v
```

## Common errors

| Symptom | Cause | Action |
| --- | --- | --- |
| `commit ... is not reachable` | Shallow cache lacks the locked ancestor | Re-run; the adapter fetches the SHA, then deepens the tracked ref |
| `cannot reach ...` | Network or repository rename | Keep the lock; fix the source URL in `sources.toml` |
| `file removed upstream but adapted locally` | Upstream deleted a file you modified | Decide deliberately; sync will not delete it |
| `upstream license changed` | License file differs between A and C | Human review; sync is blocked |
| Plan lists local differences but nothing safe | No upstream movement, or adaptations | Expected; `preserve` is not a failure |

## Acceptance

- `python -m unittest discover -s tests/upstream -v` is green.
- `upstream sync --dry-run` writes nothing.
- `upstream check --json` names every source and its state.
- A generated application has no upstream files or command.
- Every new mapping has `source`, `upstream`, `local`, `kind` and, for directories, `mode = "tree"`.

## References

- `docs/upstream/README.md`
- `docs/research/upstream-audit.md`
- `docs/research/dependency-matrix.md`
- `tests/upstream/` — executable contract for every classification.
