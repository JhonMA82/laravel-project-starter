#!/usr/bin/env bash
# Acceptance for the real LPS-managed Docker path.
#
# Requires a running Docker daemon and the lps binary under test:
#   scripts/acceptance-docker.sh ./lps [go|rust] [postgres|mysql]
#
# It creates two projects with the same name in different directories, checks
# that their containers and volumes do not collide, verifies the runtime
# identity inside the container and restarts a stopped container through
# `lps setup`. It removes only the containers and volumes it created.
set -euo pipefail

binary=${1:-./lps}
backend=${2:-go}
database=${3:-postgres}
binary=$(cd "$(dirname "$binary")" && pwd)/$(basename "$binary")
case "$backend" in go|rust) ;; *) echo "backend must be go or rust" >&2; exit 2 ;; esac
case "$database" in postgres|mysql) ;; *) echo "database must be postgres or mysql" >&2; exit 2 ;; esac
command -v docker >/dev/null 2>&1 || { echo "docker CLI is required" >&2; exit 2; }
docker info >/dev/null 2>&1 || { echo "the Docker daemon is not available" >&2; exit 2; }

work=$(mktemp -d)
before=$(mktemp)
after=$(mktemp)
trap 'diagnose_mysql' ERR
trap 'cleanup' EXIT
diagnose_mysql() {
  [ "$database" = "mysql" ] || return 0
  [ -f "$work/one/.lps/container.env" ] || return 0
  file_password=$(grep '^MYSQL_ROOT_PASSWORD=' "$work/one/.lps/container.env" | cut -d= -f2- || true)
  container=$(docker ps --format '{{.Names}}' --filter label=com.lps.managed=true 2>/dev/null | while read -r name; do grep -qx "$name" "$before" || echo "$name"; done | head -n1 || true)
  [ -n "$container" ] || return 0
  env_password=$(docker inspect -f '{{range .Config.Env}}{{println .}}{{end}}' "$container" 2>/dev/null | sed -n 's/^MYSQL_ROOT_PASSWORD=//p' | head -n1 || true)
  printf 'mysql bootstrap hash: file=%s env=%s\n' \
    "$(printf '%s' "$file_password" | sha256sum | cut -d' ' -f1)" \
    "$(printf '%s' "$env_password" | sha256sum | cut -d' ' -f1)"
}

cleanup() {
  # A failure before the first `after` snapshot must still remove the container
  # that `lps new` created.
  docker ps --format '{{.Names}}' --filter label=com.lps.managed=true 2>/dev/null | sort > "$after" || true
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

parse_dsn() {
  dsn=$(grep '^DATABASE_URL=' "$1/.env" | cut -d= -f2-)
  rest=${dsn#*://}
  user=${rest%%:*}
  db=${rest#*/}; db=${db%%\?*}
  case "$user" in *[!A-Za-z0-9_]*) echo "unsafe app user $user" >&2; exit 1 ;; esac
  case "$db" in *[!A-Za-z0-9_]*) echo "unsafe database $db" >&2; exit 1 ;; esac
}

check_role() {
  dir=$1
  container=$2
  parse_dsn "$dir"
  if [ "$database" = "postgres" ]; then
    state=$(docker exec "$container" psql -U postgres -tAc \
      "select r.rolsuper::text || '|' || r.rolbypassrls::text || '|' || r.rolcreatedb::text from pg_roles r where r.rolname = '$user'")
    [ "$state" = "false|false|false" ] || { echo "app role is not restricted: $state" >&2; exit 1; }
    docker exec "$container" psql -U postgres -d "$db" -tAc 'select 1' >/dev/null
    echo "app role $user: $state"
    return
  fi
  root_password=$(grep '^MYSQL_ROOT_PASSWORD=' "$dir/.lps/container.env" | cut -d= -f2-)
  [ -n "$root_password" ] || { echo "the managed MySQL root password is missing" >&2; exit 1; }
  config=$(mktemp)
  printf '[client]\nuser=root\npassword=%s\n' "$root_password" > "$config"
  chmod 600 "$config"
  docker cp "$config" "$container:/tmp/lps-accept.cnf" >/dev/null
  rm -f "$config"
  docker exec "$container" mysql --defaults-extra-file=/tmp/lps-accept.cnf -N -e \
    "select user,host from mysql.user where user = '$user'" | grep -q "$user" || {
      echo "the MySQL application user does not exist" >&2; exit 1;
    }
  grants=$(docker exec "$container" mysql --defaults-extra-file=/tmp/lps-accept.cnf -N -e \
    "show grants for '$user'@'%'")
  echo "$grants" | grep -q 'SELECT, INSERT, UPDATE, DELETE' || {
    echo "the MySQL application user lacks DML: $grants" >&2; exit 1;
  }
  if echo "$grants" | grep -q 'ALL PRIVILEGES'; then
    echo "the MySQL application user has ALL PRIVILEGES: $grants" >&2; exit 1;
  fi
  docker exec "$container" mysql --defaults-extra-file=/tmp/lps-accept.cnf -e "use \`$db\`; select 1" >/dev/null
  echo "app role $user: DML only"
  docker exec "$container" rm -f /tmp/lps-accept.cnf >/dev/null
}

echo "== first project ($backend/$database) =="
"$binary" new demo \
  --backend "$backend" --template studio-admin --profile saas \
  --database "$database" --target "$work/one" --yes --no-start

docker ps --format '{{.Names}}' --filter label=com.lps.managed=true | sort > "$after"
created=0
while read -r name; do
  [ -n "$name" ] || continue
  grep -qx "$name" "$before" || created=$((created + 1))
done < "$after"
[ "$created" -eq 1 ] || { echo "expected one new managed container, got $created" >&2; exit 1; }
container=$(while read -r name; do grep -qx "$name" "$before" || echo "$name"; done < "$after" | head -n1)
check_role "$work/one" "$container"

echo "== second project with the same name =="
"$binary" new demo \
  --backend "$backend" --template studio-admin --profile saas \
  --database "$database" --target "$work/two" --yes --no-start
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

echo "OK: managed $database containers, distinct projects, restricted role, restart reconciliation"
