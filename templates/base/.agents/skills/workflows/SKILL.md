---
name: workflows
description: Implement durable jobs, human approvals and recovery.
---

# workflows

Follow src/starter/enterprise.rs. Use native #[workflow], Run::step and wait_for. Persist decisions before reactivation, and retry a failed dispatch through the scheduler. Verify a real worker drives the state and reprocessing preserves consistency.
