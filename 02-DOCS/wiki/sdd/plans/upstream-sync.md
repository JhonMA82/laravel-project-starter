---
type: plan
title: Upstream Sync — technical plan
description: Components, contracts and sequencing for the upstream subsystem.
tags: [sdd, plan, upstream]
timestamp: 2026-12-02T04:20:00Z
topic: sdd
slug: upstream-sync
status: approved-autopilot
---

# Plan — Upstream Sync

## 0. Global constraints

- Python 3.11+ standard library only. No new runtime dependency.
- Commands run non-interactively on Linux, macOS and Windows.
- `templates/base` never imports this subsystem; the dispatcher lives in the repository root.
- File contents are compared as bytes; no encoding normalization can hide a difference.
- No write outside the repository root; path traversal is rejected.
- The lock is written last and only after every selected source completes.
- Network access is read-only. `status`, `diff` against cached trees, and `report` work offline.

## 1. Context and constraints

Spec `upstream-sync.md` (AC1–AC13), constitution §1, §3, §4. The repository already has
`Cargo.lock`, `package-lock.json`, `docs/research/upstream-*.md` and `.starter-cache` ignored.
The current lock facts are: Laravel Rust 0.1.4 (published), skeleton `af5a71e…`, framework branch
`3693a2d…`, Studio Admin `57dba9d…`.

## 2. Architecture

```text
starter.py (root dispatcher)
  └─ tools/upstream.py
       ├─ config.py      load/validate sources, mappings, policies, lock
       ├─ model.py       dataclasses: Source, Mapping, PlanItem, Plan, Report
       ├─ gitrepo.py     git plumbing: resolve ref, list tree, read blob, fetch
       ├─ registry.py    crates.io / npm / local file registries (read-only)
       ├─ compare.py     three-way classification A/B/C per mapping
       ├─ sync.py        transactional apply with backups + injected writer
       ├─ verify.py      quality gates from policies.toml
       └─ cli.py         status/check/diff/plan/sync/verify/report
  upstream/
       ├─ sources.toml · mappings.toml · policies.toml · upstream.lock
       ├─ patches/ (empty by design) · reports/ (generated)
```

Single responsibility per module; the CLI is a thin adapter. External boundary: git binary and
HTTP registries. Internal boundary: normalized `Snapshot` objects so comparison never touches git.

Key decision: **compare normalized snapshots, not live trees**. A/C are read from fetched git
objects; B is read from disk. This makes dry-run, tests, interruption and reporting deterministic.

## 3. Interfaces and contracts

```text
Source(id, repo, category A|B|C, integration, ref, license, strategy, tests[])
Mapping(source, upstream_path, local_path, kind exact|adapted|own|generated|license, binary)
Lock(sources: {id: {ref, resolved_commit, recorded_at, license}})
Snapshot(files: {upstream_path: bytes}, tree_ref)

GitAdapter.resolve(ref) -> commit
GitAdapter.snapshot(commit, paths) -> Snapshot
RegistryAdapter.current(source) -> ref | error
compare(source, mapping, base, target, local) -> Item
  Item(status safe|preserve|conflict|blocked|added|removed|unchanged,
       reason, upstream_path, local_path)
plan(sources, lock, target, local_root) -> Plan(items)
apply(plan, writer) -> ApplyResult(written, skipped, conflicts)
report(plan, checks) -> markdown | json
```

`writer` is injectable so a failing write can be tested without production test hooks.

Classification:

| Base | Local | Target | Result |
| --- | --- | --- | --- |
| = target | any | = base | unchanged |
| = target | = base | changed | safe update |
| = target | changed | = base | preserve local |
| changed | = base | changed | safe update |
| changed | changed, ≠ target | changed | conflict |
| absent | present | present | conflict (local owns path) |
| absent | absent | present | safe add |
| present | = base | absent | safe remove |
| present | changed | absent | conflict (adapted file deleted upstream) |

## 4. Data model and flow

`sources.toml` declares category, repo, tracked ref, license and update strategy. `mappings.toml`
maps upstream files/directories to local paths with a kind. `upstream.lock` stores the last accepted
commit per source plus license hash. `policies.toml` lists verify commands and blocked dependency
constraints. Flow: load → resolve target refs (check) → snapshots → compare → plan → apply →
verify → write lock → report.

## 5. Testing strategy

| Criterion | Level | Check |
| --- | --- | --- |
| AC1 | unit | parse repository manifests; required keys present |
| AC2–AC3 | unit + CLI | fixture git repo; unchanged/update/network error |
| AC4–AC5 | unit | table-driven A/B/C fixtures for every classification |
| AC6–AC8 | unit + CLI | dry-run mtime/content; injected failing writer; idempotent rerun |
| AC9 | unit | fake command exits 1 → verify fails |
| AC10 | CLI | JSON parses; Markdown has sections |
| AC11 | unit | all fifteen scenarios named |
| AC12 | integration | generated app tree has no upstream files |
| AC13 | static | workflow YAML assertions |

Fakes: local git repositories created in temp dirs; HTTP registry replaced by a local JSON file
through `UPSTREAM_REGISTRY_FIXTURE`; verify commands replaced by `python -c` in temp policy.

## 6. Sequencing and dependencies

Manifest/lock → config loader → git adapter → comparison → plan/sync → CLI → tests → CI workflows →
docs and skills → generated-app exclusion check. Tests are written alongside each module
(TDD where behavior is non-trivial); the full suite runs last.

## 7. Risks and open decisions

| Risk | Trigger | Impact | Mitigation |
| --- | --- | --- | --- |
| Git output differs by platform | Windows paths/CRLF | wrong diff | `-z` parsing, bytes, path normalization to `/`, test |
| Binary assets | logos, images | corruption | byte comparison, no text decode |
| Partial sync | disk error | mixed state | backup + rollback + lock last |
| License drift | upstream license change | legal | `license` mapping compared, sync blocked |
| Network flakiness | remote down | no update info | per-source `error`, non-zero only with `--strict` |
| Generated apps inherit tooling | copy of tools | contract violation | exclusion test + root-only dispatcher |
| Semantics of adapted files | Studio Admin | false safe update | kind `adapted` always preserves unless target == local; conflicts listed |

## Tasks

<!-- generated by tasks on 2026-12-02; IDs are stable, do not renumber -->

| ID | [P] | Task | Done-check | Depends-on | Trace | Risk |
| --- | --- | --- | --- | --- | --- | --- |
| T001 |  | Add manifest, lock, mappings and policies | `python -m unittest tests.upstream.test_config` green; all files parse | — | AC1 | 1 |
| T002 |  | Implement config/model loaders | same test verifies required keys and lock facts | T001 | AC1, AC2 | 1 |
| T003 |  | Implement git snapshot adapter | fixture repo resolves commit and reads blobs byte-identically | T002 | AC3, AC4 | 1 |
| T004 |  | Implement three-way comparison and plan | table test covers all nine rows plus license | T003 | AC4, AC5 | 1 |
| T005 |  | Implement transactional sync | dry-run no writes; injected failure restores; rerun idempotent | T004 | AC6, AC7, AC8 | 2 |
| T006 |  | Implement CLI commands and dispatcher | `python starter.py upstream status --json` parses; report MD/JSON | T005 | AC2, AC9, AC10 | 2 |
| T007 |  | Add upstream test suite | `python -m unittest discover -s tests/upstream -v` green | T006 | AC11 | 1 |
| T008 |  | Add CI monitor and verification workflows | YAML parses; permissions `contents: read`; schedule + dispatch | T006 | AC13 | 2 |
| T009 |  | Prove generated-app exclusion | generate temp app; assert no `upstream/`, `tools/upstream.py`, workflow | T007 | AC12 | 1 |
| T010 |  | Document subsystem and skill | `docs/upstream/README.md`; skill `upstream-maintenance`; links valid | T007 | AC1, AC10 | 0 |
| T011 |  | Verify full change | unittest + `python starter.py upstream status` + `report` + `verify` per policy | all | all | — |

## Review workload forecast

~1,600 changed lines across Python tooling, four data files, tests, two workflows and docs. Max risk
tier 2 (CI workflows and root entry point) → three refuters and human approval. Delivery: single
branch, PR parked for human because tier 2. `review-after`: provisional constitution, assumptions in
the spec, and the CRLF diagnosis.
