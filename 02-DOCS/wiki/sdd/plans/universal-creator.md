---
type: plan
title: Universal Laravel Go & Rust application creator
slug: universal-creator
spec: 02-DOCS/wiki/sdd/specs/universal-creator.md
date: 2026-12-04
status: approved-in-autopilot
---

# Plan — Universal Laravel Go & Rust application creator

## 0. Global constraints

- Creator: Go 1.27, module `github.com/JhonMA82/laravel-project-starter`, binary `lps`.
- Generated Go: Laravel Go `go.laravel.com v0.2.0`, Go 1.27, module `app`.
- Generated Rust: Laravel Rust `laravel-rust = 0.1.4`, Rust 1.99+, library `app`.
- Frontend: Inertia 3.8, React 19.3, TypeScript 5.9 strict, Tailwind 4.3, Vite Plus 1.8.
- Databases: SQLite, PostgreSQL 18, MySQL 8.4. SQLite is the verified default in this environment.
- No PHP/Composer/Python in the creator runtime or generated-app runtime.
- Generated apps must build and test outside this repository; no relative imports back to the starter.
- All claims in docs must point to a command run or be marked unverified.

## 1. Context & constraints

- Spec acceptance criteria AC1–AC11.
- Constitution: stack canon, evidence-only done, security floor, Studio Admin UX floor.
- Existing repository: Laravel Rust 0.1.4 starter with Studio Admin, 218 template files, Python scaffold, upstream Python tooling, Playwright E2E and three-OS CI.
- Official skeletons generated and inspected on 2026-12-04: Laravel Go 0.2.0 and Laravel Rust 0.2.0. The Rust starter remains on 0.1.4 because its Studio Admin implementation and lockfile are verified against that API.
- The creator must be usable offline for composition; only environment installation and upstream checks use the network.

## 2. Architecture

```mermaid
flowchart LR
  CLI[lps CLI] --> CAT[Catalog resolver]
  CAT --> COMP[Composer]
  COMP --> ASSETS[Embedded templates]
  COMP --> PATCH[Structured patches]
  COMP --> MAN[starter.json manifest]
  CLI --> ENV[Environment manager]
  CLI --> VER[Verification engine]
  CLI --> DEV[Dev runner]
  ASSETS --> GO[Go clean/studio]
  ASSETS --> RS[Rust clean/studio]
  COMP --> OUT[Atomic target publish]
```

- **CLI** — Cobra commands, human/JSON output, stable exit codes (0 success, 1 failure, 2 usage, 3 unsupported combination, 4 verification failure).
- **Catalog** — embedded YAML: frameworks, backends, templates, profiles, capabilities, databases, compatibility rules. Single source for validation and `templates list`/`capabilities list`.
- **Composer** — pure function: request → plan (files, patches, env, manifest, warnings). Apply writes into a temp directory and renames into place. No mutation of an existing target.
- **Templates** — full file trees embedded in the binary: `templates/go/clean`, `templates/go/studio`, `templates/rust/clean`, `templates/rust/studio`, plus conditional capability directories. Each tree carries `template.yaml` with provenance and file conditions.
- **Environment manager** — detection only by default; `doctor --fix` and `setup` install through official installers and require explicit authorization. No global tool is replaced.
- **Verification engine** — runs the selected profile's checks against a generated app and writes a report; never claims a check that did not execute.
- **Dev runner** — starts backend/queue/frontend as child processes, waits for readiness, opens the browser, and owns shutdown of only its own processes.

The single most important decision: **compose from embedded, version-pinned full trees instead of calling `laravel new` at generation time.** It makes generation deterministic, offline, testable and independent of the user's Laravel CLI version. The official skeletons are copied into the trees at homologation time and recorded in `upstream/provenance`.

## 3. Interfaces & contracts

```text
catalog.Resolve(Request) (Resolution, error)

Request {
  Name, Identifier, Target, Backend, Template, Database, Profile string
  Tenancy *bool; Locale, Theme, Storage string
  Customers, Examples, Docker, DryRun, Yes, JSON bool
}

Resolution {
  Plan { Files []File, Patches []Patch, Env map[string]string,
         Manifest Manifest, Warnings []string, Steps []Step }
  FrameworkVersion, TemplateVersion string
}

compose.Apply(Plan, target string) (Result, error)

doctor.Inspect(Config) []Check
verify.Run(app string, profile string, opts Options) Report
```

- A `File` carries source tree, relative path, condition and mode.
- A `Patch` is typed (`toml`, `json`, `env`, `text-unique`) and fails on a non-unique or missing anchor.
- `Manifest` is written as `starter.json` and contains no secrets.
- Every command's JSON envelope: `{ "status": "ok|error", "command": "...", "plan": {...}, "diagnostics": [...], "error": {...} }`.

## 4. Data model & flow

- Catalog is static YAML, embedded and validated at startup; invalid catalog fails the build test, not the user's run.
- Generation flow: validate request → resolve catalog → resolve requirements → plan files/patches → if dry-run print and stop → apply to temp dir → write env/manifest → atomically publish → optionally install, migrate, verify, start.
- Generated manifest: `schema`, `starter_version`, `backend`, `framework_version`, `template`, `template_version`, `profile`, `capabilities`, `database`, `locale`, `theme`, `managed_files`, `provenance`.
- Capability overlays are additive file sets plus typed patches. Removing a capability is not automatic; an unsupported combination is refused before generation.

## 5. Testing strategy

| Criterion | Level | Proof |
| --- | --- | --- |
| AC1 supported generation | integration | `go test ./internal/compose` golden + real temp generation; `lps new --dry-run --json` shape |
| AC2 dry-run writes nothing | unit/integration | target absent; plan file list non-empty; temp dir unchanged |
| AC3 Go app builds/migrates | integration | `go build ./...`, `go test ./tests/...` in generated Go app |
| AC4 Rust app builds/migrates | integration | `cargo check`, `cargo test` in generated Rust app |
| AC5 auth redirect | integration | generated Go/Rust test client GET admin route → 302/401 |
| AC6 authorization | integration | user without permission POST → 403; policy test |
| AC7 tenant isolation | integration | two-tenant fixture; foreign row → 404/403 |
| AC8 Studio themes | e2e/manual | Playwright screenshot + console error check when browser available; otherwise recorded unverified |
| AC9 unsupported combination | unit | resolver error + exit code 3; target not created |
| AC10 doctor | unit/integration | fake PATH fixtures; JSON diagnostics |
| AC11 standalone | integration | move starter; generated app still builds/tests |

Fakes: network and installers are faked in unit tests; the real environment is used for the final integration run. Database tests use SQLite temp files. Playwright is optional; if Chromium cannot run, the report says so.

## 6. Sequencing & dependencies

1. Asset/catalog foundation.
2. CLI surface and composer.
3. Clean templates for both backends.
4. Rust Studio preservation and composition.
5. Go Studio core capabilities, then tenancy/enterprise.
6. Verification, docs, CI, final evidence.

The creator and the Rust template are independent after the composer exists. Go Studio backend slices are sequential because they share bootstrap/routes/migrations.

## 7. Risks & open decisions

| Risk | Trigger | Impact | Mitigation |
| --- | --- | --- | --- |
| Laravel Go beta API drift | `go build` failures against v0.2.0 docs | High | Read the installed module source as truth; pin v0.2.0; record every API used |
| Rust 0.1.4 vs current 0.2.0 | upstream release | Medium | Keep 0.1.4 verified now; document upgrade path and block unverified features |
| Go capability port too large | many handlers/models | High | Vertical slices; block unverified profiles instead of faking; test each slice |
| Frontend contract drift Go/Rust | pages expect exact prop names | High | Shared TypeScript types and snapshot assertions per page |
| Build times | cargo/npm on each integration | Medium | `cargo check` for iteration; full test/build once per final combination |
| Cross-platform claims | no Windows/macOS runner here | Medium | Claim only Linux amd64 as verified; keep CI matrix for dispositive runs |
| Existing Python tooling | upstream maintenance scripts | Low | Keep optional; never required by `lps` or generated apps |

Rollback: all work is on `main`; `git revert` of the feature commits returns the previous Rust-only starter. Generated apps are standalone and unaffected.

## 8. Tasks

<!-- generated by tasks on 2026-12-04; IDs are stable, do not renumber -->

| ID | [P] | Task | Done-check | Depends-on | Trace | Risk |
| --- | --- | --- | --- | --- | --- | --- |
| T001 |  | Restructure assets into `templates/{go,rust}/{clean,studio}` and embed them | `go build ./...`; embedded FS contains all four trees | — | AC1, AC11 | 1 |
| T002 |  | Implement catalog + resolver with compatibility rules | `go test ./internal/catalog` green; unsupported combo returns typed error | T001 | AC1, AC9 | 1 |
| T003 |  | Implement CLI root, JSON envelopes and exit codes | `go test ./internal/cli`; `lps --json versions` valid JSON | T002 | AC1, AC10 | 1 |
| T004 | [P] | Implement composer plan/apply with atomic publish | `go test ./internal/compose`; target untouched on failure | T002 | AC1, AC2 | 1 |
| T005 | [P] | Implement environment inspector and doctor | fake-PATH tests; `lps doctor --json` on host | T003 | AC10 | 1 |
| T006 |  | Implement `new` interactive and non-interactive flows | `lps new ... --dry-run`; wizard smoke in PTY | T003, T004, T005 | AC1, AC2 | 1 |
| T007 |  | Implement `templates`, `capabilities`, `versions`, `update` commands | CLI tests; JSON output matches catalog | T003 | AC1 | 1 |
| T008 |  | Create embedded Go clean tree from official 0.2.0 skeleton | generated clean app `go build ./...` and `go test ./...` | T001 | AC3, AC11 | 1 |
| T009 |  | Create embedded Rust clean tree from the pinned 0.1.4 skeleton | generated clean app `cargo check`/`cargo test` | T001 | AC4, AC11 | 1 |
| T010 |  | Preserve and compose Rust Studio template + profiles | generated rust studio app `cargo test`; `starter.json` matches | T004, T009 | AC4, AC8 | 1 |
| T011 |  | Implement Go Studio auth, account and dashboard | generated Go app: login redirect test, dashboard Inertia assert | T008 | AC3, AC5 | 2 |
| T012 |  | Implement Go users, roles, permissions and audit | policy + audit tests; users page renders | T011 | AC6 | 2 |
| T013 |  | Implement Go notifications, documents, preferences and API tokens | feature tests green; migrations apply | T012 | AC1 | 2 |
| T014 |  | Implement Go shared-database tenancy with negative isolation test | two-org test: foreign row 404/403 | T013 | AC7 | 2 |
| T015 |  | Implement Go enterprise capabilities (webhooks/approvals) or block them | supported path tests; unsupported path refused with evidence | T014 | AC9 | 2 |
| T016 |  | Share Studio Admin frontend and capability-aware navigation | `npm run types:check` + `npm run build` in both generated apps | T010, T015 | AC8 | 1 |
| T017 |  | Generate AGENTS.md, skills and starter manifest per capability set | generated app skill links resolve; no missing capability references | T016 | AC8, AC11 | 1 |
| T018 |  | Implement verify engine and dev runner | `lps verify` runs real checks; `lps dev` opens only when `/up` ready | T006 | AC3, AC4 | 1 |
| T019 |  | Rewrite docs, research reports and compatibility matrix | docs examples run; no command absent from CLI | T018 | AC1, AC10 | 1 |
| T020 |  | CI matrix, final integration and verification record | `go test ./...`; generated Go/Rust checks green; report written | all | AC1–AC11 | 2 |

## Review workload forecast

| Dimension | Forecast | Why |
| --- | --- | --- |
| Estimated changed lines | 6,000–10,000 | Go CLI, Go backend, templates, docs |
| Files / areas | 150+ | `cmd/`, `internal/`, `catalog/`, `templates/go`, docs, CI |
| Risk | tier 2 | auth, tenancy, migrations, secrets, CI workflows |
| Suggested delivery | autochain + human approval for the tier-2 slices | review inside each task, three refuters for auth/tenancy/migrations |
