---
name: notifications
description: Issue scope-bound notifications and manage read state.
---

# notifications

Use notifications::enqueue with a deterministic event key, and write it inside the mutation transaction when coupled to a record, and let enqueue dispatch after commit. Keep recipient and scope bound. Add a browser test for creation and read state. Recheck current membership for workers and Reverb channels.
