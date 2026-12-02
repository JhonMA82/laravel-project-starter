---
name: multi-tenancy
description: Implement organization-scoped queries, jobs, files and integrations.
---

# multi tenancy

Resolve Scope via tenancy::authorize or authorize_stored. Use Scope::query and compose scope_id into relations and uniqueness. Check membership after switching and before delayed jobs. Use E2E for a cross-organization list, detail, file or export rejection.
