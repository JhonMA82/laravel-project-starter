---
name: deployment
description: Operate the application with Docker/Compose, migrations, workers, scheduler and backups. Use before a deploy or when changing infrastructure; verify by building and starting the container.
---

# Deployment

## Artifacts

- `Dockerfile` — production build.
- `compose.yaml` — app, PostgreSQL and worker composition.
- `.env.compose.example` — required variables, no secrets.
- `docs/deployment/README.md` — procedures.

## Deploy checklist

1. Build the image from a clean checkout.
2. Generate `APP_KEY` outside the image; never bake it in.
3. Run migrations as a one-off with `migrate --force`.
4. Start the app; wait for `/up`.
5. Start `queue:work`; start the scheduler if the profile uses it.
6. Confirm persistent storage for SQLite/files is mounted.
7. Check logs and health after restart.

## Commands

```sh
docker build -t studio-admin-architecture .
docker run --rm -e APP_KEY=... studio-admin-architecture key:generate --show
docker compose up -d
docker compose exec app migrate --force
docker compose logs --tail=100 app worker
```

SQLite URL example: `sqlite:///srv/app/storage/app/db.sqlite?mode=rwc`. PostgreSQL uses
`DATABASE_URL`; do not commit it.

## Updates and rollback

- Framework update: use official Laravel Rust/Cargo procedures, then rerun migrations and tests.
- Dependency update: lockfile change + CI, never a floating branch.
- Backup database and uploaded files before a migration.
- Rollback: previous image + restore backup; reverse migrations only when the migration is reversible.
- Generated apps never use a starter-specific upgrade command.

## Limits

Do not claim Docker, macOS or Windows verification without an executed build. Record the exact
command and result in `docs/verification/results.md`.

## References

`docs/deployment/README.md` · `compose.yaml` · `Dockerfile`
