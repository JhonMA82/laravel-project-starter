# Acceptance runbooks

The current evidence is verification run `47962372977` (**29/29**) and
acceptance run `47962381921` (**26/26**) on `1a9c2a1`: 24/24 data combinations,
real `postgres-security`, managed PostgreSQL/MySQL, the S3 application-driver
inventory, the six-job dev loop, clean installs and platform installs. This
runbook remains for re-running the gates on a disposable runner; the
development host has no Docker daemon. Nothing here publishes v1.0.

## Managed Docker container (G05)

Requirements: Docker daemon, Go 1.27, Node 24, Rust 1.99 (for the Rust matrix).

```sh
go build -o lps ./cmd/lps
scripts/acceptance-docker.sh ./lps go
scripts/acceptance-docker.sh ./lps rust
```

The script:

1. creates a Go/Rust Studio Admin SaaS project on PostgreSQL and MySQL with
   LPS-managed Docker and runs the full install and verify;
2. reads the PostgreSQL application role and requires `rolsuper=false`,
   `rolbypassrls=false`, `rolcreatedb=false`; checks the MySQL runtime has DML
   only on the application database and the migrator can read its numbered
   test-database copies;
3. creates a second project with the same name in another directory and
   requires a different container and volume;
4. stops the first container and reruns
   `lps setup --force --skip-install --skip-build --skip-verify --skip-admin`,
   requiring the container to be running again with no duplicate;
5. removes only the containers and volumes it created.

CI: `.github/workflows/acceptance.yml` → `docker-provisioner` (matrix `go`,
`rust`, `postgres`, `mysql`). Executed green in run `47934327059`; the local
host has no daemon.

## Development runner on Windows and macOS (G16)

Requirements: Node 24, Go 1.27, Rust 1.99 for the Rust matrix, a generated
Studio app per backend.

```sh
node scripts/dev-loop-check.mjs --binary ./lps --target app --timeout-seconds 300
node scripts/dev-loop-check.mjs --binary ./lps --target app --timeout-seconds 300 --browser-shim
```

The harness starts `lps dev` on a port it first occupies itself, so it proves
the documented fallback without touching the foreign listener. It waits for the
real readiness line, requires `/up` and a non-empty `/login`, then:

- Unix: sends `SIGINT` to `lps`, requires exit 0, a free port and no listener
  left behind;
- Windows: sends `taskkill /T` (graceful), requires the process tree and port
  to disappear; if a forced `taskkill /T /F` is needed, the scenario fails.

With `--browser-shim` on Linux/macOS the harness prepends an instrumented
`xdg-open`/`open` and requires exactly one call with the readiness URL. It is
not a graphical browser: a real desktop opening must be recorded separately.
Windows reports the instrumented browser check as **not run** because there is
no cross-platform shim for `rundll32`.

CI: `.github/workflows/acceptance.yml` → `dev-loop` (Go/Rust × Ubuntu,
Windows, macOS) is **6/6 green** in run `47962381921`. The failure paths
(early exit, missing frontend, timeout, browser-once-after-ready) run on the
three portable OS jobs in `.github/workflows/verification.yml`; the Windows
browser test skips by design. Windows Go/Rust use `.lps/dev.stop`; Windows
`--browser-shim` honestly reports `not-run`.

## Physical journal failures (G15) — BLOCKED on the development host

The development host has no Docker daemon and no disposable volume/network
namespace, so physical ENOSPC and a real network cut were not executed. The
following runbook is the executable procedure; do not call G15 PASS until these
logs exist.

### ENOSPC during extraction and project state

Use a bounded filesystem owned by the job, never the host disk. The following
requires root to mount a loop image; in CI use an ephemeral job.

```sh
work=$(mktemp -d)
img="$work/disk.img"
truncate -s 24M "$img"
mkfs.ext4 -q "$img"
mkdir -p "$work/mnt"
sudo mount -o loop "$img" "$work/mnt"
sudo chown "$(id -u):$(id -g)" "$work/mnt"
mkdir -p "$work/mnt/tmp" "$work/mnt/home" "$work/mnt/app-state"
export TMPDIR="$work/mnt/tmp" HOME="$work/mnt/home"
# Leave less space than the extraction needs.
dd if=/dev/zero of="$work/mnt/fill" bs=1M count=20 status=none
./lps new demo --backend rust --template clean --profile clean \
  --database sqlite --target "$work/app" --yes --no-start
# Expected: a real ENOSPC from the extraction/state write, not a simulated error.
# The previous install journal and any healthy toolchain must remain intact.
sudo umount "$work/mnt"
rm -rf "$work"
```

Restore space or remount larger, rerun `lps setup --target app`, and require the
last valid stage to be reused rather than replaced by a partial install. Repeat
with the project `.lps/` directory on the bounded volume to force the state-write
case.

### Real network cut with a failing proxy

A failure proxy is a real transport cut, not a fake HTTP error: it accepts the
connection, forwards it, then destroys both sockets.

```sh
node -e '
const net = require("net");
net.createServer((client) => {
  const upstream = net.connect(443, process.argv[1]);
  let bytes = 0;
  client.pipe(upstream);
  upstream.pipe(client);
  const cut = () => { client.destroy(); upstream.destroy(); };
  client.on("data", (chunk) => { bytes += chunk.length; if (bytes > 262144) cut(); });
  upstream.on("data", (chunk) => { bytes += chunk.length; if (bytes > 262144) cut(); });
  client.on("error", cut); upstream.on("error", cut);
}).listen(18080, "127.0.0.1");
' static.rust-lang.org &
proxy=$!
HTTPS_PROXY=http://127.0.0.1:18080 ./lps setup --target app --force
kill "$proxy"
# Restore connectivity and rerun setup; require the previous state to survive.
./lps setup --target app
```

The proxy only affects the child environment. For a total cut, run the same
child inside `unshare -n` with a loopback-only network; for a Docker-owned
service, `docker network disconnect`/`connect` is the real cut.

### Service crash between container creation and journal save

With Docker available, start `lps setup` for a managed PostgreSQL/MySQL target,
wait until `docker ps --filter label=com.lps.managed=true` shows the new
container, then `kill -9` the `lps` process. Rerun `lps setup`: the intent
journal must reconcile the existing container, not create a second one or
delete its volume. Repeat with the kill before the first `docker run` and after
the container is healthy. Preserve the journal and container logs as evidence.

## S3-backed tenancy activation (G08)

Requirements: S3-compatible server, AWS CLI, `jq`, read-only credentials scoped
to the bucket/prefix, and the migrator connection in `.lps/migrate.env` for
PostgreSQL/MySQL (or a reviewed file produced with the same authoritative key
list).

```sh
# 1. The generated app lists its configured disk and emits complete,
#    generated_at, objects, unowned and missing. For PostgreSQL/MySQL the CLI
#    reads every document key through the migrator connection and recomputes
#    both discrepancies, so RLS cannot hide rows.
lps capabilities add tenancy --target app --dry-run

# 2. Offline review: the owned-keys file must be the authoritative list from
#    the migrator connection, not the runtime role. The script emits both
#    discrepancies and certifies complete=true.
AWS_ENDPOINT_URL=http://127.0.0.1:9090 \
  scripts/s3-inventory.sh lps-test scopes/0/ owned-keys.txt s3-inventory.json
lps capabilities add tenancy --target app --dry-run \
  --storage-inventory s3-inventory.json
```

The CLI never holds S3 credentials for the app path: the generated app lists
with its configured driver, and the CLI only reads the resulting JSON. The
reviewed file must declare `"disk": "s3"`, `"complete": true`, a
`generated_at`/`generated_at_unix` no older than 24 hours, a prefix that is
empty or ends in `scopes/0/`, and both `unowned` and `missing`. An empty `{}` is
not evidence of an empty bucket and is rejected with a regeneration request.
Any object without a document row and any document row whose object is absent
blocks activation; the preflight moves, copies and deletes nothing.

CI: `.github/workflows/acceptance.yml` → `s3-provisioner`. It starts S3Mock,
creates the bucket, uploads two unowned and one owned object, fills the
generated app's S3 settings and runs `lps capabilities add tenancy` for Go and
Rust. The job exercises the app-driver inventory, the unreachable-disk
fail-closed path, the reviewed inventory and the empty complete plan.
Assignment stays a reviewed operation.

## What remains before v1.0

- The candidate suites are green on `1a9c2a1`: verification `47962372977`
  (29/29) and acceptance `47962381921` (26/26).
- G15: physical ENOSPC and a real network cut still need the executable
  procedure above on a disposable runner; a unit test is not equivalent. This
  is the only gate still BLOCKED.
- G16: all six dev-loop jobs pass; the instrumented browser launcher runs on
  Linux/macOS, Windows reports it not run, and a real graphical desktop opening
  still needs a graphical session. G16 remains PARTIAL until the owner accepts
  that or a graphical check runs.
- G17: the signed-bundle acceptance was not repeated on this candidate; the
  self-update unit tests pass. No release/tag/key was created.
- G04: the clean Ubuntu container and platform installs pass; a Windows/macOS
  clean host without preinstalled Go/Rust/Node was not re-executed.
- Rust outgoing webhooks: signed inbound webhooks are implemented; outgoing
  endpoint/delivery remains an owner decision (`catalog/capabilities.yaml`
  marks `webhooks` as `partial`).
- No v1.0 tag or release is published. The owner decides whether the residual
  limits are acceptable for v1.0.
