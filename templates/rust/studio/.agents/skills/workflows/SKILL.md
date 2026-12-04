---
name: workflows
description: Implement durable jobs, approvals and exports with idempotency, retries and tenant context. Use for asynchronous or multi-step domain operations; do not build a parallel workflow engine.
---

# Workflows

## Primitives

- `#[job]`/`Queueable` for one-shot asynchronous work.
- `#[workflow]` for durable multi-step state that survives a restart.
- Scheduler/worker commands for periodic work.
- Export/approval examples live in `src/starter/enterprise.rs`.

## Rules

- Persist the authorized actor and tenant scope before queueing.
- Re-check authorization in the worker; a stale queue must not bypass a revoked membership.
- Make handlers idempotent: repeated delivery produces the same final state.
- Use a transaction for state transitions; record terminal failure explicitly.
- Retry transient errors with backoff; do not retry validation/permission errors forever.
- A cancelled workflow stops at a checkpoint and records the reason.
- Export files are private and authorized on download; their metadata follows the same scope.

## Test matrix

1. Success path with real worker.
2. Duplicate delivery.
3. Transient failure then retry.
4. Definitive failure.
5. Worker restart mid-step.
6. Revoked tenant/user before resume.
7. Two approvals of the same record.
8. Cancellation.

## Commands

```sh
cargo run --locked -- queue:work
cargo test --locked
npm run test:e2e
```

## Acceptance

- A resumed workflow keeps its recorded context.
- Repeated events do not duplicate side effects.
- The database and exported artifacts agree after a failure.
- No alternative workflow engine is introduced.

## References

`docs/workflows/README.md` · `src/starter/enterprise.rs` · `tests/e2e/operations.spec.ts`
