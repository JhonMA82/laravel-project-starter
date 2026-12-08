package services

import (
	"strings"
	"testing"
)

func TestRoleProblemsRejectsEveryElevationPath(t *testing.T) {
	safe := PostgresReport{User: "app", Database: "app"}
	if problems := roleProblems(safe); len(problems) != 0 {
		t.Fatalf("a safe role was rejected: %v", problems)
	}
	cases := []struct {
		name   string
		mutate func(*PostgresReport)
		want   string
	}{
		{"superuser", func(r *PostgresReport) { r.Superuser = true }, "superuser"},
		{"bypassrls", func(r *PostgresReport) { r.BypassRLS = true }, "BYPASSRLS"},
		{"createrole", func(r *PostgresReport) { r.CreateRole = true }, "create roles"},
		{"createdb", func(r *PostgresReport) { r.CreateDB = true }, "create databases"},
		{"database owner", func(r *PostgresReport) { r.DatabaseOwner = true }, "owns the application database"},
		{"database create", func(r *PostgresReport) { r.DatabaseCreate = true }, "create schemas"},
		{"schema owner", func(r *PostgresReport) { r.SchemaOwner = true }, "owns the public schema"},
		{"schema create", func(r *PostgresReport) { r.SchemaCreate = true }, "create objects"},
		{"membership", func(r *PostgresReport) {
			r.Memberships = []RoleMembership{{Name: "app_migrator"}}
		}, `member of "app_migrator"`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			report := safe
			tc.mutate(&report)
			problems := strings.Join(roleProblems(report), "; ")
			if !strings.Contains(problems, tc.want) {
				t.Fatalf("problems %q do not mention %q", problems, tc.want)
			}
		})
	}
}

func TestExpectedProtectedTablesFollowsCapabilities(t *testing.T) {
	base := expectedProtectedTables(PostgresOptions{
		RequireTenant: true,
		Backend:       "laravel-go",
		Capabilities:  []string{"audit", "documents", "notifications", "tenancy"},
	})
	if strings.Join(base, ",") != "starter_documents,starter_notifications,audit_events" {
		t.Fatalf("base tenant tables = %v", base)
	}
	rustEnterprise := expectedProtectedTables(PostgresOptions{
		RequireTenant: true,
		Backend:       "laravel-rust",
		Capabilities:  []string{"audit", "documents", "notifications", "approvals", "exports", "webhooks"},
	})
	for _, name := range []string{"starter_approvals", "starter_exports", "starter_webhook_inbox"} {
		if !contains(rustEnterprise, name) {
			t.Fatalf("Rust enterprise tables %v are missing %s", rustEnterprise, name)
		}
	}
	for _, name := range []string{"starter_webhook_endpoints", "starter_webhook_deliveries"} {
		if contains(rustEnterprise, name) {
			t.Fatalf("Rust enterprise demanded a Go-only table %s: %v", name, rustEnterprise)
		}
	}
	goEnterprise := expectedProtectedTables(PostgresOptions{
		RequireTenant: true,
		Backend:       "laravel-go",
		Capabilities:  []string{"audit", "documents", "notifications", "approvals", "exports", "webhooks"},
	})
	for _, name := range []string{"starter_approvals", "starter_exports", "starter_webhook_inbox", "starter_webhook_endpoints", "starter_webhook_deliveries"} {
		if !contains(goEnterprise, name) {
			t.Fatalf("Go enterprise tables %v are missing %s", goEnterprise, name)
		}
	}
	if tenantTables := expectedProtectedTables(PostgresOptions{RequireTenant: false, Capabilities: []string{"documents"}}); tenantTables != nil {
		t.Fatalf("a non-tenant profile demanded tenant tables: %v", tenantTables)
	}
}

func TestTableProblemsRejectsUnsafeTables(t *testing.T) {
	safe := TableSecurity{
		Name:       "starter_documents",
		RLS:        true,
		Force:      true,
		Owner:      "app_migrator",
		Privileges: map[string]bool{"SELECT": true, "INSERT": true, "UPDATE": true, "DELETE": true},
		Policies: map[string]PolicySecurity{
			"tenant_isolation": {Command: "ALL", Using: true, WithCheck: true},
		},
	}
	if problems := tableProblems("app", safe); len(problems) != 0 {
		t.Fatalf("a safe table was rejected: %v", problems)
	}
	cases := []struct {
		name   string
		mutate func(*TableSecurity)
		want   string
	}{
		{"no rls", func(table *TableSecurity) { table.RLS = false }, "does not have row level security"},
		{"no force", func(table *TableSecurity) { table.Force = false }, "does not force row level security"},
		{"owned", func(table *TableSecurity) { table.Owner = "app" }, "owns protected table"},
		{"missing dml", func(table *TableSecurity) { table.Privileges["DELETE"] = false }, "missing the DELETE grant"},
		{"truncate", func(table *TableSecurity) { table.ExtraPrivileges = []string{"TRUNCATE"} }, "TRUNCATE privilege"},
		{"grant option", func(table *TableSecurity) { table.GrantOption = true }, "can grant its privileges"},
		{"public", func(table *TableSecurity) { table.PublicPrivileges = []string{"SELECT"} }, "PUBLIC has SELECT"},
		{"missing policy", func(table *TableSecurity) { delete(table.Policies, "tenant_isolation") }, "missing the tenant_isolation policy"},
		{"wrong command", func(table *TableSecurity) {
			table.Policies["tenant_isolation"] = PolicySecurity{Command: "SELECT", Using: true, WithCheck: true}
		}, "expected ALL"},
		{"no with check", func(table *TableSecurity) {
			table.Policies["tenant_isolation"] = PolicySecurity{Command: "ALL", Using: true}
		}, "no WITH CHECK"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			table := safe
			table.Privileges = map[string]bool{"SELECT": true, "INSERT": true, "UPDATE": true, "DELETE": true}
			table.Policies = map[string]PolicySecurity{"tenant_isolation": {Command: "ALL", Using: true, WithCheck: true}}
			tc.mutate(&table)
			problems := strings.Join(tableProblems("app", table), "; ")
			if !strings.Contains(problems, tc.want) {
				t.Fatalf("problems %q do not mention %q", problems, tc.want)
			}
		})
	}
}

func TestAuditPolicyContract(t *testing.T) {
	audit := TableSecurity{
		Name:       "audit_events",
		RLS:        true,
		Force:      true,
		Owner:      "app_migrator",
		Privileges: map[string]bool{"SELECT": true, "INSERT": true, "UPDATE": true, "DELETE": true},
		Policies: map[string]PolicySecurity{
			"tenant_read":   {Command: "SELECT", Using: true},
			"tenant_insert": {Command: "INSERT", WithCheck: true},
		},
	}
	if problems := tableProblems("app", audit); len(problems) != 0 {
		t.Fatalf("the append-only audit contract was rejected: %v", problems)
	}
	audit.Policies["tenant_read"] = PolicySecurity{Command: "ALL", Using: true}
	problems := strings.Join(tableProblems("app", audit), "; ")
	if !strings.Contains(problems, "expected SELECT") {
		t.Fatalf("a tenant_read with command ALL was accepted: %q", problems)
	}
}

func contains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}
