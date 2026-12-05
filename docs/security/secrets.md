# Secrets and rotation

## What the creator writes

- `.env.example`: documented placeholders only. `APP_KEY` is empty; a database
  DSN uses `APP_DB_USER`, `APP_DB_PASSWORD` and `APP_DB_NAME`.
- `.env`: mode `0600`, a random 32-byte `APP_KEY`, and a database DSN with a
  random password, user and database name unique to that project.
- `starter.json`: managed-file hashes and provenance. It never stores a secret.
- Plans, JSON envelopes and logs: secret keys may be named; values are generated
  only in memory during `Apply`, and DSNs in messages go through
  `internal/redact`.

## If an older application committed a secret

1. Treat the key and any credentials in Git as compromised. Do not rewrite
   history automatically; coordinate with the repository owner.
2. Rotate `APP_KEY`. Rotating it invalidates encrypted columns, sessions and
   password-reset links. Back up the database first, decrypt what is needed with
   the old key, then re-encrypt after the rotation. Laravel's official key
   rotation guidance applies.
3. Rotate the database password and any mail, SMS, storage, webhook or OAuth
   secrets that shared the exposure.
4. Invalidate sessions and personal API tokens; issue new ones.
5. Remove the value from the current tree, add it to the secret manager, and
   document the incident. History may be rewritten only with explicit owner
   approval and after every clone is accounted for.

The creator never rotates or deletes user data by itself.
