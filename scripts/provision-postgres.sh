#!/usr/bin/env sh
# Provision the least-privilege PostgreSQL identities for an application DSN.
#
# Usage:
#   scripts/provision-postgres.sh BOOTSTRAP_URL APP_DSN MIGRATOR_PASSWORD [MIGRATE_ENV]
#
# BOOTSTRAP_URL is a superuser connection used only for this provisioning step.
# APP_DSN is the generated application DSN from .env. MIGRATOR_PASSWORD must be
# supplied by the operator; it is never echoed. When MIGRATE_ENV is given, the
# migrator DSN is written there with mode 0600 and nothing is printed.
set -eu

bootstrap=${1:?BOOTSTRAP_URL is required}
app_dsn=${2:?APP_DSN is required}
migrator_password=${3:?MIGRATOR_PASSWORD is required}
migrate_env=${4:-}

case "$app_dsn" in
  postgres://*) ;;
  *) echo "APP_DSN must be a postgres:// URL" >&2; exit 2 ;;
esac

rest=${app_dsn#postgres://}
credentials=${rest%%@*}
hostpath=${rest#*@}
app_user=${credentials%%:*}
app_password=${credentials#*:}
hostport=${hostpath%%/*}
database=${hostpath#*/}
database=${database%%\?*}
migrator_user="${app_user}_migrator"

case "$app_user" in
  *[!A-Za-z0-9_]*) echo "APP_DSN has an unsafe user name" >&2; exit 2 ;;
esac
case "$database" in
  ''|*[!A-Za-z0-9_]*) echo "APP_DSN has an unsafe database name" >&2; exit 2 ;;
esac

sql_password() {
  printf '%s' "$1" | sed "s/'/''/g"
}

app_password_sql=$(sql_password "$app_password")
migrator_password_sql=$(sql_password "$migrator_password")

psql "$bootstrap" -v ON_ERROR_STOP=1 <<SQL
\set ON_ERROR_STOP on
do \$lps\$
begin
  if not exists (select 1 from pg_roles where rolname = '${app_user}') then
    execute format('create role %I login password %L nosuperuser nocreatedb nocreaterole nobypassrls noinherit', '${app_user}', '${app_password_sql}');
  else
    execute format('alter role %I with login password %L nosuperuser nocreatedb nocreaterole nobypassrls noinherit', '${app_user}', '${app_password_sql}');
  end if;
  if not exists (select 1 from pg_roles where rolname = '${migrator_user}') then
    execute format('create role %I login password %L nosuperuser createdb nocreaterole nobypassrls noinherit', '${migrator_user}', '${migrator_password_sql}');
  else
    execute format('alter role %I with login password %L nosuperuser createdb nocreaterole nobypassrls noinherit', '${migrator_user}', '${migrator_password_sql}');
  end if;
end
\$lps\$;
select format('create database %I owner %I', '${database}', '${migrator_user}')
where not exists (select 1 from pg_database where datname = '${database}') \gexec
alter database "${database}" owner to "${migrator_user}";
revoke all on database "${database}" from public;
grant connect on database "${database}" to "${app_user}", "${migrator_user}";
\connect "${database}"
revoke all on schema public from public;
alter schema public owner to "${migrator_user}";
grant usage, create on schema public to "${migrator_user}";
revoke all on schema public from "${app_user}";
grant usage on schema public to "${app_user}";
reassign owned by "${app_user}" to "${migrator_user}";
revoke all on all tables in schema public from "${app_user}";
grant select, insert, update, delete on all tables in schema public to "${app_user}";
revoke all on all sequences in schema public from "${app_user}";
grant usage, select on all sequences in schema public to "${app_user}";
alter default privileges for role "${migrator_user}" in schema public
  grant select, insert, update, delete on tables to "${app_user}";
alter default privileges for role "${migrator_user}" in schema public
  grant usage, select on sequences to "${app_user}";
do \$lps\$
declare granted record;
begin
  for granted in
    select g.rolname from pg_auth_members m
    join pg_roles g on g.oid = m.roleid
    join pg_roles u on u.oid = m.member
    where u.rolname = '${app_user}'
  loop
    execute format('revoke %I from %I', granted.rolname, '${app_user}');
  end loop;
end
\$lps\$;
alter role "${app_user}" set search_path = public;
alter role "${migrator_user}" set search_path = public;
SQL

if [ -n "$migrate_env" ]; then
  umask 077
  mkdir -p "$(dirname "$migrate_env")"
  printf 'DATABASE_URL=postgres://%s:%s@%s/%s\n' "$migrator_user" "$migrator_password" "$hostport" "$database" > "$migrate_env"
  chmod 600 "$migrate_env"
fi
