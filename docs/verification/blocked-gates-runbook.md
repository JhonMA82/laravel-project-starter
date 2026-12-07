# Prepared acceptance runbooks

These gates need infrastructure that is not present on the development host.
Nothing here publishes v1.0. Run each gate on a disposable runner and attach the
output to `docs/verification/v1-acceptance.md`.

## Managed Docker container (G05)

Requirements: Docker daemon, Go 1.27, Node 24, Rust 1.99 (for the Rust matrix).

```sh
go build -o lps ./cmd/lps
scripts/acceptance-docker.sh ./lps go
scripts/acceptance-docker.sh ./lps rust
```

The script:

1. creates a Go/Rust Studio Admin SaaS project on PostgreSQL with LPS-managed
   Docker and runs the full install and verify;
2. reads the application role from the container and requires
   `rolsuper=false`, `rolbypassrls=false`, `rolcreatedb=false`;
3. creates a second project with the same name in another directory and
   requires a different container and volume;
4. stops the first container and reruns
   `lps setup --force --skip-install --skip-build --skip-verify --skip-admin`,
   requiring the container to be running again with no duplicate;
5. removes only the containers and volumes it created.

CI: `.github/workflows/acceptance.yml` → `docker-provisioner` (matrix `go`,
`rust`). It is `workflow_dispatch` because it needs the Docker daemon and a
toolchain matrix. The local host reports `BLOCKED` when the daemon is absent.

## Development runner on Windows and macOS (G16)

Requirements: Node 24, Go 1.27, a generated Clean Go app.

```sh
node scripts/dev-loop-check.mjs --binary ./lps --target app --timeout-seconds 300
```

The harness starts `lps dev --no-browser`, waits for the real readiness line,
checks `/up` and `/login`, then:

- Unix: sends `SIGINT` to `lps` and requires exit 0, a free port and no
  listener left behind;
- Windows: `taskkill /T /F` because Windows does not deliver SIGINT to a native
  process tree; the check proves the tree and port are gone.

CI: `.github/workflows/acceptance.yml` → `dev-loop` (Ubuntu, Windows, macOS).
The browser is intentionally not opened in CI. The order "ready, then open
once" is covered by `TestDevOpensBrowserOnlyAfterReadiness` on Linux; a visual
desktop launch must be recorded separately on a graphical session.

## S3-backed tenancy activation (G08)

Requirements: S3-compatible server, AWS CLI, `jq`, read-only credentials scoped
to the bucket/prefix.

```sh
# 1. Review the S3 objects without an owner. OWNED_KEYS is the reviewed list
#    already mapped to a tenant, one key per line, produced from the database.
AWS_ENDPOINT_URL=http://127.0.0.1:9090 \
  scripts/s3-inventory.sh lps-test scopes/0/ owned-keys.txt s3-inventory.json

# 2. The preflight refuses without an inventory and counts the reviewed file.
lps capabilities add tenancy --target app --dry-run \
  --storage-inventory s3-inventory.json
```

The CLI never holds S3 credentials: the inventory is produced by the operator
with a read-only, prefix-scoped credential and the AWS CLI's pagination. An
empty `unowned` list allows the plan; any object remains a conflict. The file
is read-only and no object is moved, copied or deleted.

CI: `.github/workflows/acceptance.yml` → `s3-provisioner`. It starts S3Mock,
creates the bucket, uploads two unowned and one owned object, runs the inventory
script, and exercises the fail-closed path, the conflict and the empty plan.
The application's own storage driver is not invoked by this gate; a full
storage-level assignment still needs a S3Mock bucket wired into the generated
app and a reviewed migration.

## What remains before v1.0

- The Docker and dev-loop acceptance workflows must be dispatched and their
  logs attached to the report.
- Windows/macOS visual browser opening needs a graphical session and is not
  covered by CI.
- The S3 harness proves the reviewed inventory contract; a full app-level
  inventory using the generated storage driver remains pending.
- Disk-full, network interruption and abrupt-kill cases for G15 still need
  system-level fault injection.
