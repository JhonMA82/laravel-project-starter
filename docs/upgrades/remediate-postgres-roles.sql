-- Remediate a PostgreSQL runtime identity that was created as a superuser.
--
-- Replace APP_USER, APP_MIGRATOR, APP_DB, NEW_APP_PASSWORD and
-- NEW_MIGRATOR_PASSWORD. Review the file, take a pg_dump backup and run it as a
-- superuser with -v ON_ERROR_STOP=1. It is forward-only and idempotent; it
-- never drops a role, table or volume.

\set ON_ERROR_STOP on

do $lps$
begin
  if not exists (select 1 from pg_roles where rolname = 'APP_USER') then
    create role "APP_USER" login password 'NEW_APP_PASSWORD'
      nosuperuser nocreatedb nocreaterole nobypassrls noinherit;
  else
    alter role "APP_USER" with login password 'NEW_APP_PASSWORD'
      nosuperuser nocreatedb nocreaterole nobypassrls noinherit;
  end if;

  if not exists (select 1 from pg_roles where rolname = 'APP_MIGRATOR') then
    create role "APP_MIGRATOR" login password 'NEW_MIGRATOR_PASSWORD'
      nosuperuser createdb nocreaterole nobypassrls noinherit;
  else
    alter role "APP_MIGRATOR" with login password 'NEW_MIGRATOR_PASSWORD'
      nosuperuser createdb nocreaterole nobypassrls noinherit;
  end if;
end
$lps$;

do $lps$
declare
  granted record;
begin
  for granted in
    select g.rolname
    from pg_auth_members m
    join pg_roles g on g.oid = m.roleid
    join pg_roles u on u.oid = m.member
    where u.rolname = 'APP_USER'
      and (g.rolsuper or g.rolbypassrls or g.rolcreaterole)
  loop
    execute format('revoke %I from %I', granted.rolname, 'APP_USER');
  end loop;
end
$lps$;

alter database "APP_DB" owner to "APP_MIGRATOR";
revoke all on database "APP_DB" from public;
grant connect on database "APP_DB" to "APP_USER", "APP_MIGRATOR";

\connect "APP_DB"

alter schema public owner to "APP_MIGRATOR";
revoke all on schema public from public;
grant usage, create on schema public to "APP_MIGRATOR";
revoke all on schema public from "APP_USER";
grant usage on schema public to "APP_USER";

-- Transfer every object the old runtime role owned, including tables whose
-- FORCE ROW LEVEL SECURITY policies it could otherwise disable as owner.
reassign owned by "APP_USER" to "APP_MIGRATOR";

grant select, insert, update, delete on all tables in schema public to "APP_USER";
grant usage, select on all sequences in schema public to "APP_USER";
alter default privileges for role "APP_MIGRATOR" in schema public
  grant select, insert, update, delete on tables to "APP_USER";
alter default privileges for role "APP_MIGRATOR" in schema public
  grant usage, select on sequences to "APP_USER";

do $lps$
declare
  granted record;
begin
  for granted in
    select g.rolname
    from pg_auth_members m
    join pg_roles g on g.oid = m.roleid
    join pg_roles u on u.oid = m.member
    where u.rolname = 'APP_USER'
  loop
    execute format('revoke %I from %I', granted.rolname, 'APP_USER');
  end loop;
end
$lps$;

alter role "APP_USER" set search_path = public;
alter role "APP_MIGRATOR" set search_path = public;
