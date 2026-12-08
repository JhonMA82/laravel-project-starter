package services

import (
	"fmt"
	"strings"
)

// provisionSQL returns the idempotent script that creates the migrator and
// application roles. Passwords are embedded in a 0600 file that is copied into
// the container and removed afterwards; they never appear in process arguments.
func provisionSQL(database, appUser, appPassword, migratorUser, migratorPassword, databaseName string) (string, error) {
	switch database {
	case "postgres":
		return postgresProvisionSQL(appUser, appPassword, migratorUser, migratorPassword, databaseName), nil
	case "mysql":
		return mysqlProvisionSQL(appUser, appPassword, migratorUser, migratorPassword, databaseName), nil
	}
	return "", fmt.Errorf("unsupported database %q", database)
}

func postgresProvisionSQL(appUser, appPassword, migratorUser, migratorPassword, databaseName string) string {
	app := pgIdent(appUser)
	migrator := pgIdent(migratorUser)
	db := pgIdent(databaseName)
	appPassword = pgLiteral(appPassword)
	migratorPassword = pgLiteral(migratorPassword)
	var builder strings.Builder
	builder.WriteString("\\set ON_ERROR_STOP on\n")
	// Create or demote both identities. Existing containers created by older
	// LPS releases used the application DSN as POSTGRES_USER; this converges
	// them to a restricted runtime role and a dedicated migrator.
	builder.WriteString(pgRoleBlock(appUser, appPassword, false))
	builder.WriteString(pgRoleBlock(migratorUser, migratorPassword, true))
	fmt.Fprintf(&builder, "select format('create database %%I owner %%I', %s, %s) where not exists (select 1 from pg_database where datname = %s) \\gexec\n",
		pgLiteral(databaseName), pgLiteral(migratorUser), pgLiteral(databaseName))
	fmt.Fprintf(&builder, "alter database %s owner to %s;\n", db, migrator)
	fmt.Fprintf(&builder, "revoke all on database %s from public;\n", db)
	fmt.Fprintf(&builder, "grant connect on database %s to %s, %s;\n", db, app, migrator)
	fmt.Fprintf(&builder, "\\connect %s\n", db)
	builder.WriteString("revoke all on schema public from public;\n")
	fmt.Fprintf(&builder, "grant usage, create on schema public to %s;\n", migrator)
	fmt.Fprintf(&builder, "alter schema public owner to %s;\n", migrator)
	fmt.Fprintf(&builder, "revoke all on schema public from %s;\n", app)
	fmt.Fprintf(&builder, "grant usage on schema public to %s;\n", app)
	// Remove every granted role so SET ROLE cannot reach an owner or a
	// privileged identity. The application role should be standalone.
	fmt.Fprintf(&builder, `do $lps$
declare granted record;
begin
  for granted in
    select g.rolname from pg_auth_members m
    join pg_roles g on g.oid = m.roleid
    join pg_roles u on u.oid = m.member
    where u.rolname = %s
  loop
    execute format('revoke %%I from %%I', granted.rolname, %s);
  end loop;
end
$lps$;
`, pgLiteral(appUser), pgLiteral(appUser))
	// Transfer objects created by the legacy superuser application role to the
	// migrator, so the runtime identity no longer owns protected tables.
	fmt.Fprintf(&builder, "reassign owned by %s to %s;\n", app, migrator)
	fmt.Fprintf(&builder, "revoke all on all tables in schema public from %s;\n", app)
	for _, statement := range []string{"select", "insert", "update", "delete"} {
		fmt.Fprintf(&builder, "grant %s on all tables in schema public to %s;\n", statement, app)
	}
	fmt.Fprintf(&builder, "revoke all on all sequences in schema public from %s;\n", app)
	fmt.Fprintf(&builder, "grant usage, select on all sequences in schema public to %s;\n", app)
	fmt.Fprintf(&builder, "alter default privileges for role %s in schema public grant select, insert, update, delete on tables to %s;\n", migrator, app)
	fmt.Fprintf(&builder, "alter default privileges for role %s in schema public grant usage, select on sequences to %s;\n", migrator, app)
	if appUser != migratorUser {
		fmt.Fprintf(&builder, "alter role %s set search_path = public;\n", app)
	}
	fmt.Fprintf(&builder, "alter role %s set search_path = public;\n", migrator)
	return builder.String()
}

func mysqlProvisionSQL(appUser, appPassword, migratorUser, migratorPassword, databaseName string) string {
	app := myIdent(appUser)
	migrator := myIdent(migratorUser)
	db := myIdent(databaseName)
	testDatabases := myDatabasePattern(databaseName)
	appPassword = myLiteral(appPassword)
	migratorPassword = myLiteral(migratorPassword)
	var builder strings.Builder
	fmt.Fprintf(&builder, "CREATE USER IF NOT EXISTS %s@'%%' IDENTIFIED BY %s;\n", app, appPassword)
	fmt.Fprintf(&builder, "ALTER USER %s@'%%' IDENTIFIED BY %s;\n", app, appPassword)
	fmt.Fprintf(&builder, "REVOKE ALL PRIVILEGES, GRANT OPTION FROM %s@'%%';\n", app)
	fmt.Fprintf(&builder, "GRANT SELECT, INSERT, UPDATE, DELETE ON %s.* TO %s@'%%';\n", db, app)
	fmt.Fprintf(&builder, "CREATE USER IF NOT EXISTS %s@'%%' IDENTIFIED BY %s;\n", migrator, migratorPassword)
	fmt.Fprintf(&builder, "ALTER USER %s@'%%' IDENTIFIED BY %s;\n", migrator, migratorPassword)
	fmt.Fprintf(&builder, "GRANT ALL PRIVILEGES ON %s.* TO %s@'%%';\n", db, migrator)
	// The test harness creates its own database copies; the runtime role
	// never receives this privilege.
	fmt.Fprintf(&builder, "GRANT CREATE ON *.* TO %s@'%%';\n", migrator)
	// The test harness creates numbered copies beside the application database.
	// The migrator owns those copies' schema; the runtime role does not.
	fmt.Fprintf(&builder, "GRANT ALL PRIVILEGES ON %s.* TO %s@'%%';\n", testDatabases, migrator)
	builder.WriteString("FLUSH PRIVILEGES;\n")
	return builder.String()
}

// myDatabasePattern returns a grant pattern for the application database and
// its test copies, escaping MySQL's underscore and percent wildcards.
func myDatabasePattern(databaseName string) string {
	escaped := strings.NewReplacer(`\`, `\\`, `_`, `\_`, `%`, `\%`).Replace(databaseName)
	return "`" + escaped + "%`"
}

func pgRoleBlock(user, passwordLiteral string, createdb bool) string {
	flags := "nosuperuser nocreatedb nocreaterole nobypassrls noinherit"
	if createdb {
		flags = "nosuperuser createdb nocreaterole nobypassrls noinherit"
	}
	return fmt.Sprintf(`do $lps$
begin
  if not exists (select 1 from pg_roles where rolname = %s) then
    execute format('create role %%I login password %%L %s', %s, %s);
  else
    execute format('alter role %%I with login password %%L %s', %s, %s);
  end if;
end
$lps$;
`, pgLiteral(user), flags, pgLiteral(user), passwordLiteral, flags, pgLiteral(user), passwordLiteral)
}

func pgIdent(value string) string {
	return `"` + strings.ReplaceAll(value, `"`, `""`) + `"`
}

func pgLiteral(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "''") + "'"
}

func myIdent(value string) string {
	return "`" + strings.ReplaceAll(value, "`", "``") + "`"
}

func myLiteral(value string) string {
	return "'" + strings.ReplaceAll(strings.ReplaceAll(value, `\`, `\\`), "'", "''") + "'"
}
