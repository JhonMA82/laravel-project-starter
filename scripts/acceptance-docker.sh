#!/usr/bin/env bash
# Acceptance for the real LPS-managed Docker path.
#
# Requires a running Docker daemon and the lps binary under test:
#   scripts/acceptance-docker.sh ./lps [go|rust]
#
# It creates two projects with the same name in different directories, checks
# that their containers and volumes do not collide, verifies the runtime role
# inside the container and restarts a stopped container through `lps setup`.
# It removes only the containers and volumes it created.
set -euo pipefail

binary=${1:-./lps}
backend=${2:-go}
binary=$(cd "$(dirname "$binary")" && pwd)/$(basename "$binary")
case "$backend" in go|rust) ;; *) echo "backend must be go or rust" >&2; exit 2 ;; esac
command -v docker >/dev/null 2>&1 || { echo "docker CLI is required" >&2; exit 2; }
docker info >/dev/null 2>&1 || { echo "the Docker daemon is not available" >&2; exit 2; }

work=$(mktemp -d)
before=$(mktemp)
after=$(mktemp)
trap 'cleanup' EXIT
cleanup() {
  if [ -f "$after" ]; then
    while read -r name; do
      [ -n "$name" ] || continue
      if ! grep -qx "$name" "$before"; then
        volumes=$(docker inspect -f '{{range .Mounts}}{{if .Name}}{{.Name}} {{end}}{{end}}' "$name" 2>/dev/null || true)
        docker rm -f "$name" >/dev/null 2>&1 || true
        for volume in $volumes; do docker volume rm "$volume" >/dev/null 2>&1 || true; done
      fi
    done < "$after"
  fi
  rm -rf "$work" "$before" "$after"
}

docker ps --format '{{.Names}}' --filter label=com.lps.managed=true | sort > "$before"
export LPS_NO_INTERACTIVE=1
export STARTER_ADMIN_NAME="Docker Acceptance"
export STARTER_ADMIN_EMAIL="docker@example.test"
export STARTER_ADMIN_PASSWORD="docker-acceptance-password-0001"

echo "== first project =="
"$binary" new demo \
  --backend "$backend" --template studio-admin --profile saas \
  --database postgres --target "$work/one" --yes --no-start

docker ps --format '{{.Names}}' --filter label=com.lps.managed=true | sort > "$after"
created=0
while read -r name; do
  [ -n "$name" ] || continue
  grep -qx "$name" "$before" || created=$((created + 1))
done < "$after"
[ "$created" -eq 1 ] || { echo "expected one new managed container, got $created" >&2; exit 1; }

container=$(while read -r name; do grep -qx "$name" "$before" || echo "$name"; done < "$after" | head -n1)
dsn=$(grep '^DATABASE_URL=' "$work/one/.env" | cut -d= -f2-)
rest=${dsn#postgres://}
user=${rest%%:*}
db=${rest#*/}; db=${db%%\\?*}
case "$user" in *[!A-Za-z0-9_]*) echo "unsafe app user $user" >&2; exit 1 ;; esac
case "$db" in *[!A-Za-z0-9_]*) echo "unsafe database $db" >&2; exit 1 ;; esac

role_state=$(docker exec "$container" psql -U postgres -tAc \
  "select r.rolsuper::text || '|' || r.rolbypassrls::text || '|' || r.rolcreatedb::text from pg_roles r where r.rolname = '$user'")
[ "$role_state" = "false|false|false" ] || { echo "app role is not restricted: $role_state" >&2; exit 1; }
docker exec "$container" psql -U postgres -d "$db" -tAc 'select 1' >/dev/null
echo "app role $user: $role_state"

echo "== second project with the same name =="
"$binary" new demo \
  --backend "$backend" --template studio-admin --profile saas \
  --database postgres --target "$work/two" --yes --no-start
docker ps --format '{{.Names}}' --filter label=com.lps.managed=true | sort > "$after"
created=0
while read -r name; do
  [ -n "$name" ] || continue
  grep -qx "$name" "$before" || created=$((created + 1))
done < "$after"
[ "$created" -eq 2 ] || { echo "expected two managed containers, got $created" >&2; exit 1; }

echo "== stop and reconcile =="
docker stop "$container" >/dev/null
"$binary" setup --target "$work/one" --force --skip-install --skip-build --skip-verify --skip-admin
[ "$(docker inspect -f '{{.State.Running}}' "$container")" = "true" ] || { echo "the stopped container was not reconciled" >&2; exit 1; }
docker ps --format '{{.Names}}' --filter label=com.lps.managed=true | sort > "$after"
count=$(wc -l < "$after")
[ "$count" -ge 2 ] || { echo "reconciliation lost a container" >&2; exit 1; }

echo "OK: managed containers, distinct projects, restricted role, restart reconciliation"
