package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// PostgresReport is the observable privilege state of the runtime identity.
type PostgresReport struct {
	User        string
	Database    string
	Superuser   bool
	BypassRLS   bool
	CreateRole  bool
	CreateDB    bool
	Memberships []RoleMembership
	Tables      []TableSecurity
	Problems    []string
}

// RoleMembership is one role the runtime identity can assume.
type RoleMembership struct {
	Name       string
	Superuser  bool
	BypassRLS  bool
	CreateRole bool
}

// TableSecurity is the RLS state of one protected table.
type TableSecurity struct {
	Name  string
	RLS   bool
	Force bool
	Owner string
	// Privileges reports SELECT, INSERT, UPDATE and DELETE.
	Privileges map[string]bool
}

// protectedTables are the tenant-scoped tables shared by the Go and Rust
// Studio templates. A missing table is ignored; an existing one must be
// protected and must not be owned by the runtime role.
var protectedTables = []string{
	"starter_documents",
	"starter_notifications",
	"starter_approvals",
	"starter_exports",
	"starter_webhook_inbox",
	"starter_webhook_endpoints",
	"starter_webhook_deliveries",
	"audit_events",
}

func connectPostgres(ctx context.Context, dsn string) (*pgx.Conn, error) {
	connectCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	connection, err := pgx.Connect(connectCtx, dsn)
	if err != nil {
		return nil, err
	}
	return connection, nil
}

// CheckPostgresRole verifies the attributes of the runtime role using exactly
// the supplied DSN. It reports every elevation path instead of trusting a
// SET ROLE probe.
func CheckPostgresRole(ctx context.Context, dsn string) (PostgresReport, error) {
	report, err := readPostgresRole(ctx, dsn)
	if err != nil {
		return PostgresReport{}, err
	}
	if report.Superuser {
		report.Problems = append(report.Problems, "the runtime role is a superuser and bypasses every RLS policy")
	}
	if report.BypassRLS {
		report.Problems = append(report.Problems, "the runtime role has BYPASSRLS")
	}
	if report.CreateRole {
		report.Problems = append(report.Problems, "the runtime role can create roles and grant itself elevated membership")
	}
	for _, membership := range report.Memberships {
		// Any grant lets the runtime assume another identity; a migrator or
		// database owner could disable policies even without BYPASSRLS.
		report.Problems = append(report.Problems, fmt.Sprintf("the runtime role is a member of %q and can SET ROLE", membership.Name))
	}
	if len(report.Problems) > 0 {
		return report, errors.New(strings.Join(report.Problems, "; "))
	}
	return report, nil
}

// VerifyPostgres is the post-migration gate. It uses the exact runtime DSN,
// checks the role attributes and verifies that every protected table has RLS
// enabled and is not owned by the runtime identity. requireTenant also demands
// that at least one protected table exists.
func VerifyPostgres(ctx context.Context, dsn string, requireTenant bool) (PostgresReport, error) {
	report, err := readPostgresRole(ctx, dsn)
	if err != nil {
		return PostgresReport{}, err
	}
	if report.Superuser {
		report.Problems = append(report.Problems, "the runtime role is a superuser and bypasses every RLS policy")
	}
	if report.BypassRLS {
		report.Problems = append(report.Problems, "the runtime role has BYPASSRLS")
	}
	if report.CreateRole {
		report.Problems = append(report.Problems, "the runtime role can create roles and grant itself elevated membership")
	}
	for _, membership := range report.Memberships {
		// Any grant lets the runtime assume another identity; a migrator or
		// database owner could disable policies even without BYPASSRLS.
		report.Problems = append(report.Problems, fmt.Sprintf("the runtime role is a member of %q and can SET ROLE", membership.Name))
	}
	tables, err := readProtectedTables(ctx, dsn)
	if err != nil {
		return PostgresReport{}, err
	}
	report.Tables = tables
	if requireTenant && len(tables) == 0 {
		report.Problems = append(report.Problems, "tenancy is enabled but no protected tenant table exists")
	}
	for _, table := range tables {
		if !table.RLS {
			report.Problems = append(report.Problems, fmt.Sprintf("table %s does not have row level security enabled", table.Name))
		}
		if table.Owner == report.User {
			report.Problems = append(report.Problems, fmt.Sprintf("the runtime role owns protected table %s and can disable its policies", table.Name))
		}
		for _, privilege := range []string{"SELECT", "INSERT", "UPDATE", "DELETE"} {
			if !table.Privileges[privilege] {
				report.Problems = append(report.Problems, fmt.Sprintf("table %s is missing the %s grant for the runtime role", table.Name, privilege))
			}
		}
	}
	return report, nil
}

func readPostgresRole(ctx context.Context, dsn string) (PostgresReport, error) {
	connection, err := connectPostgres(ctx, dsn)
	if err != nil {
		return PostgresReport{}, fmt.Errorf("connect with the runtime DSN: %w", err)
	}
	defer connection.Close(ctx)
	queryCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	var report PostgresReport
	err = connection.QueryRow(queryCtx, `
		select current_user, current_database(),
		       r.rolsuper, r.rolbypassrls, r.rolcreaterole, r.rolcreatedb
		from pg_roles r
		where r.rolname = current_user`).Scan(
		&report.User, &report.Database,
		&report.Superuser, &report.BypassRLS, &report.CreateRole, &report.CreateDB,
	)
	if err != nil {
		return PostgresReport{}, fmt.Errorf("read the runtime role: %w", err)
	}
	rows, err := connection.Query(queryCtx, `
		select r.rolname, r.rolsuper, r.rolbypassrls, r.rolcreaterole
		from pg_auth_members m
		join pg_roles r on r.oid = m.roleid
		join pg_roles u on u.oid = m.member
		where u.rolname = current_user
		order by r.rolname`)
	if err != nil {
		return PostgresReport{}, fmt.Errorf("read role memberships: %w", err)
	}
	for rows.Next() {
		var membership RoleMembership
		if err := rows.Scan(&membership.Name, &membership.Superuser, &membership.BypassRLS, &membership.CreateRole); err != nil {
			rows.Close()
			return PostgresReport{}, err
		}
		report.Memberships = append(report.Memberships, membership)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return PostgresReport{}, err
	}
	return report, nil
}

func readProtectedTables(ctx context.Context, dsn string) ([]TableSecurity, error) {
	connection, err := connectPostgres(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("connect with the runtime DSN: %w", err)
	}
	defer connection.Close(ctx)
	queryCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	rows, err := connection.Query(queryCtx, `
		select c.relname, c.relrowsecurity, c.relforcerowsecurity,
		       pg_get_userbyid(c.relowner),
		       has_table_privilege(c.oid, 'SELECT'),
		       has_table_privilege(c.oid, 'INSERT'),
		       has_table_privilege(c.oid, 'UPDATE'),
		       has_table_privilege(c.oid, 'DELETE')
		from pg_class c
		join pg_namespace n on n.oid = c.relnamespace
		where n.nspname = 'public' and c.relkind = 'r' and c.relname = any($1)
		order by c.relname`, protectedTables)
	if err != nil {
		return nil, fmt.Errorf("read protected table security: %w", err)
	}
	defer rows.Close()
	tables := []TableSecurity{}
	for rows.Next() {
		var table TableSecurity
		var selectOK, insertOK, updateOK, deleteOK bool
		if err := rows.Scan(&table.Name, &table.RLS, &table.Force, &table.Owner, &selectOK, &insertOK, &updateOK, &deleteOK); err != nil {
			return nil, err
		}
		table.Privileges = map[string]bool{
			"SELECT": selectOK, "INSERT": insertOK, "UPDATE": updateOK, "DELETE": deleteOK,
		}
		tables = append(tables, table)
	}
	return tables, rows.Err()
}
