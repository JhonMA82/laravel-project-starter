package services

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// PostgresReport is the observable privilege state of the runtime identity.
// DatabaseOwner, SchemaOwner and the two CREATE flags describe escalation
// paths that do not require superuser or role membership.
type PostgresReport struct {
	User           string
	Database       string
	Superuser      bool
	BypassRLS      bool
	CreateRole     bool
	CreateDB       bool
	DatabaseOwner  bool
	DatabaseCreate bool
	SchemaOwner    bool
	SchemaCreate   bool
	Memberships    []RoleMembership
	Tables         []TableSecurity
	Problems       []string
}

// RoleMembership is one role the runtime identity can assume.
type RoleMembership struct {
	Name       string
	Superuser  bool
	BypassRLS  bool
	CreateRole bool
}

// PolicySecurity is one policy attached to a protected table.
type PolicySecurity struct {
	Command   string
	Using     bool
	WithCheck bool
}

// TableSecurity is the RLS state of one tenant-owned table.
type TableSecurity struct {
	Name             string
	RLS              bool
	Force            bool
	Owner            string
	Privileges       map[string]bool
	ExtraPrivileges  []string
	GrantOption      bool
	PublicPrivileges []string
	Policies         map[string]PolicySecurity
}

// PostgresOptions selects the tenant tables a generated application is
// expected to install. RequireTenant only demands the base tables; enterprise
// tables are demanded only when the manifest enables their capability.
type PostgresOptions struct {
	RequireTenant bool
	Backend       string
	Capabilities  []string
}

// tenantResolutionTables are read before the active scope is known (tokens) or
// are the containers that resolve it (memberships and invitations). A policy
// that depends on the active scope would make those lookups impossible.
var tenantResolutionTables = []string{
	"starter_api_tokens",
	"starter_memberships",
	"starter_invitations",
	"organization_memberships",
	"organization_invitations",
}

var requiredDML = []string{"SELECT", "INSERT", "UPDATE", "DELETE"}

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
	report.Problems = roleProblems(report)
	if len(report.Problems) > 0 {
		return report, errors.New(strings.Join(report.Problems, "; "))
	}
	return report, nil
}

// VerifyPostgres is the post-migration gate with no backend preference. It
// inspects every table that carries either tenant column.
func VerifyPostgres(ctx context.Context, dsn string, requireTenant bool) (PostgresReport, error) {
	return VerifyPostgresWithOptions(ctx, dsn, PostgresOptions{RequireTenant: requireTenant})
}

// VerifyPostgresWithOptions is the post-migration gate. It uses the exact
// runtime DSN, shares the role rules with CheckPostgresRole and verifies that
// every tenant-owned table is protected, has the expected policies, is not
// owned by the runtime identity and grants only the DML the product needs.
func VerifyPostgresWithOptions(ctx context.Context, dsn string, options PostgresOptions) (PostgresReport, error) {
	report, err := readPostgresRole(ctx, dsn)
	if err != nil {
		return PostgresReport{}, err
	}
	report.Problems = append(report.Problems, roleProblems(report)...)
	tables, err := readProtectedTables(ctx, dsn, options)
	if err != nil {
		return PostgresReport{}, err
	}
	report.Tables = tables
	seen := make(map[string]bool, len(tables))
	for _, table := range tables {
		seen[table.Name] = true
		report.Problems = append(report.Problems, tableProblems(report.User, table)...)
	}
	for _, name := range expectedProtectedTables(options) {
		if !seen[name] {
			report.Problems = append(report.Problems, fmt.Sprintf("expected tenant table %s is missing or does not carry a tenant column", name))
		}
	}
	return report, nil
}

// roleProblems is shared by the pre-migration and post-migration probes so the
// two gates cannot drift.
func roleProblems(report PostgresReport) []string {
	problems := []string{}
	if report.Superuser {
		problems = append(problems, "the runtime role is a superuser and bypasses every RLS policy")
	}
	if report.BypassRLS {
		problems = append(problems, "the runtime role has BYPASSRLS")
	}
	if report.CreateRole {
		problems = append(problems, "the runtime role can create roles and grant itself elevated membership")
	}
	if report.CreateDB {
		problems = append(problems, "the runtime role can create databases")
	}
	if report.DatabaseOwner {
		problems = append(problems, "the runtime role owns the application database")
	}
	if report.DatabaseCreate {
		problems = append(problems, "the runtime role can create schemas in the application database")
	}
	if report.SchemaOwner {
		problems = append(problems, "the runtime role owns the public schema and can drop or replace protected tables")
	}
	if report.SchemaCreate {
		problems = append(problems, "the runtime role can create objects in the public schema")
	}
	for _, membership := range report.Memberships {
		// Any grant lets the runtime assume another identity; a migrator or
		// database owner could disable policies even without BYPASSRLS.
		problems = append(problems, fmt.Sprintf("the runtime role is a member of %q and can SET ROLE", membership.Name))
	}
	return problems
}

func tableProblems(user string, table TableSecurity) []string {
	problems := []string{}
	if !table.RLS {
		problems = append(problems, fmt.Sprintf("table %s does not have row level security enabled", table.Name))
	}
	if !table.Force {
		problems = append(problems, fmt.Sprintf("table %s does not force row level security for its owner", table.Name))
	}
	if table.Owner == user {
		problems = append(problems, fmt.Sprintf("the runtime role owns protected table %s and can disable its policies", table.Name))
	}
	for _, privilege := range requiredDML {
		if !table.Privileges[privilege] {
			problems = append(problems, fmt.Sprintf("table %s is missing the %s grant for the runtime role", table.Name, privilege))
		}
	}
	for _, privilege := range table.ExtraPrivileges {
		problems = append(problems, fmt.Sprintf("the runtime role has the %s privilege on protected table %s", privilege, table.Name))
	}
	if table.GrantOption {
		problems = append(problems, fmt.Sprintf("the runtime role can grant its privileges on table %s to another identity", table.Name))
	}
	if len(table.PublicPrivileges) > 0 {
		problems = append(problems, fmt.Sprintf("PUBLIC has %s on protected table %s", strings.Join(table.PublicPrivileges, ", "), table.Name))
	}
	if table.Name == "audit_events" {
		problems = append(problems, policyProblems(table, "tenant_read", "SELECT", true, false)...)
		problems = append(problems, policyProblems(table, "tenant_insert", "INSERT", false, true)...)
		return problems
	}
	return append(problems, policyProblems(table, "tenant_isolation", "ALL", true, true)...)
}

func policyProblems(table TableSecurity, name, command string, requireUsing, requireWithCheck bool) []string {
	policy, ok := table.Policies[name]
	if !ok {
		return []string{fmt.Sprintf("table %s is missing the %s policy", table.Name, name)}
	}
	problems := []string{}
	if policy.Command != command {
		problems = append(problems, fmt.Sprintf("table %s policy %s has command %s; expected %s", table.Name, name, policy.Command, command))
	}
	if requireUsing && !policy.Using {
		problems = append(problems, fmt.Sprintf("table %s policy %s has no USING expression", table.Name, name))
	}
	if requireWithCheck && !policy.WithCheck {
		problems = append(problems, fmt.Sprintf("table %s policy %s has no WITH CHECK expression", table.Name, name))
	}
	return problems
}

// expectedProtectedTables derives the mandatory tenant tables from the
// manifest. Enterprise tables are only required when their capability is
// installed; a profile that does not enable them is not asked for their
// policies, though any such table that does exist is still inspected.
func expectedProtectedTables(options PostgresOptions) []string {
	if !options.RequireTenant {
		return nil
	}
	tables := []string{"starter_documents", "starter_notifications", "audit_events"}
	enabled := make(map[string]bool, len(options.Capabilities))
	for _, capability := range options.Capabilities {
		enabled[capability] = true
	}
	if enabled["approvals"] {
		tables = append(tables, "starter_approvals")
	}
	if enabled["exports"] {
		tables = append(tables, "starter_exports")
	}
	if enabled["webhooks"] {
		tables = append(tables, "starter_webhook_inbox")
		// The Rust template installs signed inbound webhooks only; Go adds the
		// queued outgoing endpoint/delivery tables.
		if options.Backend != "laravel-rust" {
			tables = append(tables, "starter_webhook_endpoints", "starter_webhook_deliveries")
		}
	}
	return tables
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
		       r.rolsuper, r.rolbypassrls, r.rolcreaterole, r.rolcreatedb,
		       pg_get_userbyid(d.datdba) = current_user,
		       has_database_privilege(current_user, current_database(), 'CREATE'),
		       pg_get_userbyid(n.nspowner) = current_user,
		       has_schema_privilege(current_user, 'public', 'CREATE')
		from pg_roles r
		join pg_database d on d.datname = current_database()
		join pg_namespace n on n.nspname = 'public'
		where r.rolname = current_user`).Scan(
		&report.User, &report.Database,
		&report.Superuser, &report.BypassRLS, &report.CreateRole, &report.CreateDB,
		&report.DatabaseOwner, &report.DatabaseCreate,
		&report.SchemaOwner, &report.SchemaCreate,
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

// readProtectedTables discovers tenant-owned tables from the live schema. A
// generated resource that adds the tenant column is inspected without a
// hardcoded list; the expected set is checked separately so a deleted table
// cannot silently reduce the gate to zero.
func readProtectedTables(ctx context.Context, dsn string, options PostgresOptions) ([]TableSecurity, error) {
	connection, err := connectPostgres(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("connect with the runtime DSN: %w", err)
	}
	defer connection.Close(ctx)
	queryCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	tenantColumns := []string{"organization_id", "scope_id"}
	switch options.Backend {
	case "laravel-go":
		tenantColumns = []string{"organization_id"}
	case "laravel-rust":
		tenantColumns = []string{"scope_id"}
	}
	rows, err := connection.Query(queryCtx, `
		select c.relname, c.relrowsecurity, c.relforcerowsecurity,
		       pg_get_userbyid(c.relowner),
		       has_table_privilege(c.oid, 'SELECT'),
		       has_table_privilege(c.oid, 'INSERT'),
		       has_table_privilege(c.oid, 'UPDATE'),
		       has_table_privilege(c.oid, 'DELETE'),
		       has_table_privilege(c.oid, 'TRUNCATE'),
		       has_table_privilege(c.oid, 'REFERENCES'),
		       has_table_privilege(c.oid, 'TRIGGER'),
		       coalesce((select bool_or(a.is_grantable)
		                 from aclexplode(coalesce(c.relacl, acldefault('r', c.relowner))) a
		                 where a.grantee = (select oid from pg_roles where rolname = current_user)), false),
		       coalesce((select array_agg(distinct a.privilege_type)
		                 from aclexplode(coalesce(c.relacl, acldefault('r', c.relowner))) a
		                 where a.grantee = 0), '{}'::text[])
		from pg_class c
		join pg_namespace n on n.oid = c.relnamespace
		where n.nspname = 'public' and c.relkind = 'r'
		  and c.relname <> all($1::text[])
		  and exists (select 1 from pg_attribute a
		              where a.attrelid = c.oid and a.attname = any($2::text[])
		                and a.attnum > 0 and not a.attisdropped)
		order by c.relname`, tenantResolutionTables, tenantColumns)
	if err != nil {
		return nil, fmt.Errorf("read protected table security: %w", err)
	}
	defer rows.Close()
	tables := []TableSecurity{}
	for rows.Next() {
		var table TableSecurity
		var selectOK, insertOK, updateOK, deleteOK, truncateOK, referencesOK, triggerOK bool
		if err := rows.Scan(
			&table.Name, &table.RLS, &table.Force, &table.Owner,
			&selectOK, &insertOK, &updateOK, &deleteOK,
			&truncateOK, &referencesOK, &triggerOK,
			&table.GrantOption, &table.PublicPrivileges,
		); err != nil {
			return nil, err
		}
		table.Privileges = map[string]bool{
			"SELECT": selectOK, "INSERT": insertOK, "UPDATE": updateOK, "DELETE": deleteOK,
		}
		if truncateOK {
			table.ExtraPrivileges = append(table.ExtraPrivileges, "TRUNCATE")
		}
		if referencesOK {
			table.ExtraPrivileges = append(table.ExtraPrivileges, "REFERENCES")
		}
		if triggerOK {
			table.ExtraPrivileges = append(table.ExtraPrivileges, "TRIGGER")
		}
		sort.Strings(table.PublicPrivileges)
		table.Policies = map[string]PolicySecurity{}
		tables = append(tables, table)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// Release the first result set before opening the policy query on the same
	// connection.
	rows.Close()
	if len(tables) == 0 {
		return tables, nil
	}
	names := make([]string, 0, len(tables))
	for _, table := range tables {
		names = append(names, table.Name)
	}
	policyRows, err := connection.Query(queryCtx, `
		select tablename, policyname, cmd, qual is not null, with_check is not null
		from pg_policies
		where schemaname = 'public' and tablename = any($1::text[])
		order by tablename, policyname`, names)
	if err != nil {
		return nil, fmt.Errorf("read protected table policies: %w", err)
	}
	defer policyRows.Close()
	policies := make(map[string]map[string]PolicySecurity, len(tables))
	for index := range tables {
		policies[tables[index].Name] = map[string]PolicySecurity{}
	}
	for policyRows.Next() {
		var tableName string
		var policy PolicySecurity
		var policyName string
		if err := policyRows.Scan(&tableName, &policyName, &policy.Command, &policy.Using, &policy.WithCheck); err != nil {
			return nil, err
		}
		policies[tableName][policyName] = policy
	}
	if err := policyRows.Err(); err != nil {
		return nil, err
	}
	for index := range tables {
		tables[index].Policies = policies[tables[index].Name]
	}
	return tables, nil
}
