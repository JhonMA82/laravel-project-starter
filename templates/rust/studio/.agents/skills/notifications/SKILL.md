---
name: notifications
description: Build the persistent notification inbox, unread counters, preferences and realtime updates. Use when adding a notification type or changing read state; broadcasting needs an authorized private channel.
---

# Notifications

## Contract

- Notifications persist per user (and organization when tenancy is enabled).
- The unread count is shared through `_starter.notifications`, not fetched only on the inbox page.
- Marking read is idempotent and authorized by ownership.
- Preferences choose channels per notification type; they do not hide security-critical notices.
- Realtime uses private, authorized channels; reconnect after network loss and unsubscribe on logout.

## Add a notification type

1. Define a stable type key and channel policy.
2. Persist the notification for the target user(s) inside the domain transaction or a queued job.
3. Render the type in the inbox with a safe label; do not trust user HTML.
4. Update the unread counter used by the shell.
5. Add a preference only if the user may opt out.
6. Test read/unread, cross-user access and organization switching.

## Realtime

`laravel-echo`/`pusher-js` are installed. The server authorizes channel membership in
`src/routes/channels.rs`. Tests without a Reverb server must not claim realtime verification; use
the persistent inbox and mark the realtime path pending until a compatible server runs.

## Acceptance

- A notification created in another page updates the shell counter after reload or broadcast.
- Another user cannot mark it read.
- Switching organization does not show the previous tenant's notifications.
- Logout disconnects realtime subscriptions.

## References

`docs/architecture/README.md` · `src/starter/notifications.rs` · `src/routes/channels.rs`
