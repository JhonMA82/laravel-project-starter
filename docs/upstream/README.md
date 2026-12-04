# Upstream maintenance

This subsystem belongs to the **starter repository**, not to generated applications. It records
where incorporated code came from, detects published changes, compares three revisions and applies
only the changes that cannot lose a local adaptation.

## Manifest

```text
upstream/
├── sources.toml      sources, category, tracked ref, license, update strategy
├── mappings.toml     upstream path -> local path, kind and comparison mode
├── policies.toml     quality gates, protected kinds and lock policy
├── upstream.lock     last accepted revision and license digest per source
├── patches/          reserved for reviewed, explicit patches
└── reports/          generated reports (not hand-edited)
```

Categories:

| Category | Meaning | Update path |
| --- | --- | --- |
| A | Conventional dependency | cargo / npm and the official lockfile |
| B | Incorporated or adapted code | three-way comparison and controlled sync |
| C | Evaluated reference | re-check the catalogue; never copied automatically |

Mapping kinds: `exact`, `adapted`, `own`, `generated`, `license`. `own` and `generated` are never
written by a synchronization. A `tree` mapping compares every blob under the upstream directory.

## Commands

All commands are non-interactive and safe in CI.

```sh
python starter.py upstream status                 # lock, recorded dates, cached local differences
python starter.py upstream check                  # read-only registry/remote detection
python starter.py upstream diff --source X        # every classification, flat
python starter.py upstream plan                   # safe / preserve / conflict / blocked
python starter.py upstream sync --dry-run         # default; writes nothing
python starter.py upstream sync --apply           # safe changes, transactional
python starter.py upstream verify                 # policies.toml quality gates
python starter.py upstream report --output upstream/reports/upstream-report.md
```

Add `--json` for machine-readable output. `--source` is repeatable. `--target <commit>` compares or
synchronizes against a specific immutable revision.

## Three-way comparison

```text
A = revision recorded in upstream.lock
B = local file
C = current upstream revision
```

- `B == A` and `C != A`: safe update.
- `B != A` and `C == A`: local adaptation preserved.
- `B != A`, `C != A`, `B != C`: conflict for `exact` files; `adapted` files are preserved and
  listed for review.
- A file added upstream is written only if the local path does not exist.
- A file removed upstream is deleted only if the local copy was untouched.
- A license change blocks the source and prevents the lock from advancing.

The synchronizer never claims to resolve semantic migrations (for example Next.js routing to
Inertia). Those remain explicit review work.

## Lock policy

`upstream.lock` advances only when every selected source completes without conflicts or blocked
items. `--apply` with a conflict applies the safe files from clean sources, reports the conflict and
keeps the lock at the previous revision. Re-running after resolving the conflict is idempotent;
`checked_at` records the last accepted synchronization (`check` is read-only).

## Current audit (2026-12-02)

- `laravel-rust` 0.1.4 is the latest published crate; skeleton `0.x` = `af5a71e…`, framework `0.x`
  = `3693a2d…`.
- Studio Admin `main` = `57dba9d…`.
- `@inertiajs/react` 3.11.0 is published, but the starter follows the skeleton lock (3.8.0), so it
  appears as a manual dependency update, not as a safe file synchronization.
- The available Spatie ports pin `laravel-rust =0.1.0`; they are recorded as incompatible references
  until upstream publishes a version compatible with 0.1.4.

## Tests

```sh
python -m unittest discover -s tests/upstream -v
```

Fixtures create local git repositories; no test needs a network or a commercial credential.
Scenarios cover unchanged, update, add, remove, modification, local adaptation, compatible change,
conflict, license change, incompatible dependency, network failure, interrupted apply, protected
files, dry-run and idempotency.

## Generated applications

`lps new` composes the embedded tree and the selected profile. The Python entry point only runs upstream maintenance. The upstream subsystem lives only
at the repository root, so a generated application contains no `upstream/`, no `tools/upstream/` and
no upstream workflow. Existing applications update Laravel Rust with the official framework tools,
never with a starter-specific upgrade command.

## Resolution procedure

1. Run `upstream check` and `upstream plan`.
2. Read `safe`, then `preserve`, `conflict` and `blocked`. Conflicts name the local path and reason.
3. Apply safe changes with `upstream sync --apply` if the plan has no conflicts; otherwise inspect
   each conflict first.
4. Re-run the relevant tests and `upstream verify`.
5. Commit the files and `upstream.lock` together. A lock change without its code is a broken record.
6. For a Studio Admin adaptation, repeat the component adaptation against the new revision and
   record the decision in `docs/research/upstream-provenance.md`.
