package services

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

// These tests run against a disposable PostgreSQL server. They create and drop
// their own database and roles; the bootstrap DSN must be a superuser that can
// do both. They are skipped when the environment variable is absent, so the
// default `go test ./...` remains hermetic.

const postgresTestPassword = "lps-integration-password-0001"

type postgresFixture struct {
	bootstrap    *pgx.Conn
	admin        *pgx.Conn
	runtime      *pgx.Conn
	database     string
	appUser      string
	migratorUser string
	runtimeDSN   string
}

func TestPostgresSecurityGateIntegration(t *testing.T) {
	bootstrapDSN := os.Getenv("LPS_TEST_POSTGRES_BOOTSTRAP_DSN")
	if bootstrapDSN == "" {
		t.Skip("LPS_TEST_POSTGRES_BOOTSTRAP_DSN is not set")
	}
	fixture := newPostgresFixture(t, bootstrapDSN)
	report, err := VerifyPostgresWithOptions(t.Context(), fixture.runtimeDSN, tenantGateOptions())
	if err != nil {
		t.Fatalf("the runtime probe failed: %v", err)
	}
	if len(report.Problems) > 0 {
		t.Fatalf("a least-privilege fixture was rejected: %v", report.Problems)
	}
	if len(report.Tables) != 3 {
		t.Fatalf("inspected tables = %v; want documents, notifications and audit_events", report.Tables)
	}
	for _, table := range report.Tables {
		if !table.RLS || !table.Force || table.Owner == report.User {
			t.Fatalf("table %s is not protected: %#v", table.Name, table)
		}
	}
}

func TestPostgresSecurityGateRejectsUnsafeStateIntegration(t *testing.T) {
	bootstrapDSN := os.Getenv("LPS_TEST_POSTGRES_BOOTSTRAP_DSN")
	if bootstrapDSN == "" {
		t.Skip("LPS_TEST_POSTGRES_BOOTSTRAP_DSN is not set")
	}
	cases := []struct {
		name   string
		mutate func(*testing.T, *postgresFixture)
		want   string
	}{
		{"createdb", func(t *testing.T, f *postgresFixture) {
			execAdmin(t, f, "alter role "+pgIdent(f.appUser)+" createdb")
		}, "create databases"},
		{"superuser", func(t *testing.T, f *postgresFixture) {
			execAdmin(t, f, "alter role "+pgIdent(f.appUser)+" superuser")
		}, "superuser"},
		{"bypassrls", func(t *testing.T, f *postgresFixture) {
			execAdmin(t, f, "alter role "+pgIdent(f.appUser)+" bypassrls")
		}, "BYPASSRLS"},
		{"membership", func(t *testing.T, f *postgresFixture) {
			execAdmin(t, f, "grant "+pgIdent(f.migratorUser)+" to "+pgIdent(f.appUser))
			if _, err := f.runtime.Exec(t.Context(), "set role "+pgIdent(f.migratorUser)); err != nil {
				t.Fatalf("the fixture did not create a real SET ROLE path: %v", err)
			}
			if _, err := f.runtime.Exec(t.Context(), "reset role"); err != nil {
				t.Fatal(err)
			}
		}, "can SET ROLE"},
		{"no rls", func(t *testing.T, f *postgresFixture) {
			execAdmin(t, f, "alter table starter_documents disable row level security")
		}, "does not have row level security"},
		{"no force rls", func(t *testing.T, f *postgresFixture) {
			execAdmin(t, f, "alter table starter_documents no force row level security")
		}, "does not force row level security"},
		{"missing policy", func(t *testing.T, f *postgresFixture) {
			execAdmin(t, f, "drop policy tenant_isolation on starter_documents")
		}, "missing the tenant_isolation policy"},
		{"missing table", func(t *testing.T, f *postgresFixture) {
			execAdmin(t, f, "drop table starter_notifications cascade")
		}, "expected tenant table starter_notifications is missing"},
		{"runtime owns table", func(t *testing.T, f *postgresFixture) {
			execAdmin(t, f, "alter table starter_documents owner to "+pgIdent(f.appUser))
		}, "owns protected table"},
		{"extra privilege", func(t *testing.T, f *postgresFixture) {
			execAdmin(t, f, "grant truncate on starter_documents to "+pgIdent(f.appUser))
		}, "TRUNCATE privilege"},
		{"public privilege", func(t *testing.T, f *postgresFixture) {
			execAdmin(t, f, "grant select on starter_documents to public")
		}, "PUBLIC has SELECT"},
		{"database owner", func(t *testing.T, f *postgresFixture) {
			execAdmin(t, f, "alter database "+pgIdent(f.database)+" owner to "+pgIdent(f.appUser))
		}, "owns the application database"},
		{"schema create", func(t *testing.T, f *postgresFixture) {
			execAdmin(t, f, "grant create on schema public to "+pgIdent(f.appUser))
		}, "create objects in the public schema"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fixture := newPostgresFixture(t, bootstrapDSN)
			tc.mutate(t, fixture)
			report, err := VerifyPostgresWithOptions(t.Context(), fixture.runtimeDSN, tenantGateOptions())
			if err != nil {
				t.Fatalf("the runtime probe failed: %v", err)
			}
			problems := strings.Join(report.Problems, "; ")
			if !strings.Contains(problems, tc.want) {
				t.Fatalf("problems %q do not mention %q", problems, tc.want)
			}
		})
	}
}

func TestPostgresTenantIsolationIntegration(t *testing.T) {
	bootstrapDSN := os.Getenv("LPS_TEST_POSTGRES_BOOTSTRAP_DSN")
	if bootstrapDSN == "" {
		t.Skip("LPS_TEST_POSTGRES_BOOTSTRAP_DSN is not set")
	}
	fixture := newPostgresFixture(t, bootstrapDSN)
	ctx := t.Context()
	if _, err := fixture.admin.Exec(ctx, `insert into starter_documents (organization_id, path) values (1, 'one'), (2, 'two')`); err != nil {
		t.Fatal(err)
	}

	// A transaction-local setting must isolate reads, writes, updates and
	// deletes; a cross-tenant insert must be rejected by WITH CHECK.
	tx, err := fixture.runtime.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `select set_config('app.organization_id', '1', true)`); err != nil {
		t.Fatal(err)
	}
	var count int
	if err := tx.QueryRow(ctx, `select count(*) from starter_documents`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("scope 1 sees %d documents; want 1", count)
	}
	tag, err := tx.Exec(ctx, `update starter_documents set path = 'changed' where organization_id = 2`)
	if err != nil {
		t.Fatal(err)
	}
	if tag.RowsAffected() != 0 {
		t.Fatalf("scope 1 updated %d rows of another tenant", tag.RowsAffected())
	}
	tag, err = tx.Exec(ctx, `delete from starter_documents where organization_id = 2`)
	if err != nil {
		t.Fatal(err)
	}
	if tag.RowsAffected() != 0 {
		t.Fatalf("scope 1 deleted %d rows of another tenant", tag.RowsAffected())
	}
	if _, err := tx.Exec(ctx, `savepoint cross_tenant`); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `insert into starter_documents (organization_id, path) values (2, 'cross')`); err == nil {
		t.Fatal("a cross-tenant insert was accepted")
	}
	// PostgreSQL aborts the transaction on an RLS violation; the savepoint lets
	// the same transaction prove that an own-tenant insert still succeeds.
	if _, err := tx.Exec(ctx, `rollback to savepoint cross_tenant`); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `insert into starter_documents (organization_id, path) values (1, 'mine')`); err != nil {
		t.Fatalf("an own-tenant insert was rejected: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}

	// Reuse the same connection with a different scope: no setting may leak.
	tx, err = fixture.runtime.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `select set_config('app.organization_id', '2', true)`); err != nil {
		t.Fatal(err)
	}
	count = 0
	if err := tx.QueryRow(ctx, `select count(*) from starter_documents`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("scope 2 sees %d documents; want 1", count)
	}
	var path string
	if err := tx.QueryRow(ctx, `select path from starter_documents`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	if path != "two" {
		t.Fatalf("scope 2 read %q; want its own row", path)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}

	// With no setting, the migration's global scope 0 must see no tenant rows.
	count = 0
	if err := fixture.runtime.QueryRow(ctx, `select count(*) from starter_documents`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("unset scope sees %d tenant rows", count)
	}
}

func TestPostgresRuntimeCannotEscalateIntegration(t *testing.T) {
	bootstrapDSN := os.Getenv("LPS_TEST_POSTGRES_BOOTSTRAP_DSN")
	if bootstrapDSN == "" {
		t.Skip("LPS_TEST_POSTGRES_BOOTSTRAP_DSN is not set")
	}
	fixture := newPostgresFixture(t, bootstrapDSN)
	ctx := t.Context()
	for _, statement := range []string{
		"set role " + pgIdent(fixture.migratorUser),
		"alter table starter_documents disable row level security",
		"alter table starter_documents owner to " + pgIdent(fixture.appUser),
		"drop policy tenant_isolation on starter_documents",
		"create table app_owned (id integer)",
	} {
		if _, err := fixture.runtime.Exec(ctx, statement); err == nil {
			t.Errorf("the runtime role accepted %q", statement)
		}
	}
	// A non-owner GRANT to PUBLIC only emits a warning in PostgreSQL. The gate
	// must still find the table unchanged, so check the effective state below.
	if _, err := fixture.runtime.Exec(ctx, "grant select on starter_documents to public"); err != nil {
		t.Logf("grant to PUBLIC returned %v; the effective state is checked next", err)
	}
	clean, err := VerifyPostgresWithOptions(ctx, fixture.runtimeDSN, tenantGateOptions())
	if err != nil {
		t.Fatalf("the runtime probe failed: %v", err)
	}
	if len(clean.Problems) > 0 {
		t.Fatalf("a rejected escalation attempt changed the protected state: %v", clean.Problems)
	}
	// A real grant creates a real SET ROLE path, so the gate must reject the
	// membership instead of trusting a failed probe.
	if _, err := fixture.admin.Exec(ctx, "grant "+pgIdent(fixture.migratorUser)+" to "+pgIdent(fixture.appUser)); err != nil {
		t.Fatal(err)
	}
	if _, err := fixture.runtime.Exec(ctx, "set role "+pgIdent(fixture.migratorUser)); err != nil {
		t.Fatalf("the fixture did not create a real SET ROLE path: %v", err)
	}
	if _, err := fixture.runtime.Exec(ctx, "reset role"); err != nil {
		t.Fatal(err)
	}
	report, err := VerifyPostgresWithOptions(ctx, fixture.runtimeDSN, tenantGateOptions())
	if err != nil {
		t.Fatalf("the runtime probe failed: %v", err)
	}
	if !strings.Contains(strings.Join(report.Problems, "; "), "can SET ROLE") {
		t.Fatalf("the membership was accepted: %v", report.Problems)
	}
}

func tenantGateOptions() PostgresOptions {
	return PostgresOptions{
		RequireTenant: true,
		Backend:       "laravel-go",
		Capabilities:  []string{"audit", "documents", "notifications", "tenancy"},
	}
}

func newPostgresFixture(t *testing.T, bootstrapDSN string) *postgresFixture {
	t.Helper()
	ctx := t.Context()
	bootstrap, err := pgx.Connect(ctx, bootstrapDSN)
	if err != nil {
		t.Fatalf("connect to the bootstrap database: %v", err)
	}
	suffix := fmt.Sprintf("lps_%d", time.Now().UnixNano())
	fixture := &postgresFixture{
		bootstrap:    bootstrap,
		database:     suffix,
		appUser:      suffix + "_app",
		migratorUser: suffix + "_migrator",
	}
	t.Cleanup(func() { fixture.cleanup() })
	for _, role := range []string{fixture.appUser, fixture.migratorUser} {
		if _, err := bootstrap.Exec(ctx, fmt.Sprintf(
			"create role %s login password %s nosuperuser nocreatedb nocreaterole nobypassrls noinherit",
			pgIdent(role), pgLiteral(postgresTestPassword))); err != nil {
			t.Fatalf("create role %s: %v", role, err)
		}
	}
	if _, err := bootstrap.Exec(ctx, fmt.Sprintf("create database %s owner %s", pgIdent(fixture.database), pgIdent(fixture.migratorUser))); err != nil {
		t.Fatalf("create the test database: %v", err)
	}
	baseConfig, err := pgx.ParseConfig(bootstrapDSN)
	if err != nil {
		t.Fatalf("parse the bootstrap DSN: %v", err)
	}
	fixture.admin = connectDSN(t, postgresDSNFromConfig(baseConfig, baseConfig.User, baseConfig.Password, fixture.database))
	migratorDSN := postgresDSNFromConfig(baseConfig, fixture.migratorUser, postgresTestPassword, fixture.database)
	migrator, err := pgx.Connect(ctx, migratorDSN)
	if err != nil {
		t.Fatalf("connect as the migrator: %v", err)
	}
	defer migrator.Close(ctx)

	for _, statement := range []string{
		"revoke all on schema public from public",
		"alter schema public owner to " + pgIdent(fixture.migratorUser),
		"grant usage, create on schema public to " + pgIdent(fixture.migratorUser),
		"grant usage on schema public to " + pgIdent(fixture.appUser),
	} {
		if _, err := fixture.admin.Exec(ctx, statement); err != nil {
			t.Fatalf("%s: %v", statement, err)
		}
	}
	for _, statement := range postgresFixtureSchema {
		if _, err := migrator.Exec(ctx, statement); err != nil {
			t.Fatalf("%s: %v", statement, err)
		}
	}
	for _, statement := range []string{
		"grant select, insert, update, delete on all tables in schema public to " + pgIdent(fixture.appUser),
		"grant usage, select on all sequences in schema public to " + pgIdent(fixture.appUser),
	} {
		if _, err := fixture.admin.Exec(ctx, statement); err != nil {
			t.Fatalf("%s: %v", statement, err)
		}
	}
	fixture.runtimeDSN = postgresDSNFromConfig(baseConfig, fixture.appUser, postgresTestPassword, fixture.database)
	fixture.runtime = connectDSN(t, fixture.runtimeDSN)
	return fixture
}

var postgresFixtureSchema = []string{
	`create table starter_documents (
		id bigint generated by default as identity primary key,
		organization_id bigint not null default 0,
		path text not null
	)`,
	`create table starter_notifications (
		id bigint generated by default as identity primary key,
		organization_id bigint not null default 0
	)`,
	`create table audit_events (
		id bigint generated by default as identity primary key,
		organization_id bigint not null default 0
	)`,
	`alter table starter_documents enable row level security`,
	`alter table starter_documents force row level security`,
	`create policy tenant_isolation on starter_documents
		using (organization_id = coalesce(nullif(current_setting('app.organization_id', true), '')::bigint, 0))
		with check (organization_id = coalesce(nullif(current_setting('app.organization_id', true), '')::bigint, 0))`,
	`alter table starter_notifications enable row level security`,
	`alter table starter_notifications force row level security`,
	`create policy tenant_isolation on starter_notifications
		using (organization_id = coalesce(nullif(current_setting('app.organization_id', true), '')::bigint, 0))
		with check (organization_id = coalesce(nullif(current_setting('app.organization_id', true), '')::bigint, 0))`,
	`alter table audit_events enable row level security`,
	`alter table audit_events force row level security`,
	`create policy tenant_read on audit_events for select
		using (organization_id = coalesce(nullif(current_setting('app.organization_id', true), '')::bigint, 0))`,
	`create policy tenant_insert on audit_events for insert with check (true)`,
}

func (fixture *postgresFixture) cleanup() {
	ctx := context.Background()
	if fixture.runtime != nil {
		_ = fixture.runtime.Close(ctx)
	}
	if fixture.admin != nil {
		_ = fixture.admin.Close(ctx)
	}
	if fixture.bootstrap == nil || fixture.bootstrap.IsClosed() {
		return
	}
	for _, statement := range []string{
		"drop database if exists " + pgIdent(fixture.database) + " with (force)",
		"drop role if exists " + pgIdent(fixture.appUser),
		"drop role if exists " + pgIdent(fixture.migratorUser),
	} {
		_, _ = fixture.bootstrap.Exec(ctx, statement)
	}
	_ = fixture.bootstrap.Close(ctx)
}

func execAdmin(t *testing.T, fixture *postgresFixture, statement string) {
	t.Helper()
	if _, err := fixture.admin.Exec(t.Context(), statement); err != nil {
		t.Fatalf("%s: %v", statement, err)
	}
}

func connectDSN(t *testing.T, dsn string) *pgx.Conn {
	t.Helper()
	connection, err := pgx.Connect(t.Context(), dsn)
	if err != nil {
		t.Fatalf("connect with the fixture DSN: %v", err)
	}
	return connection
}

func postgresDSNFromConfig(config *pgx.ConnConfig, user, password, database string) string {
	port := int(config.Port)
	if port == 0 {
		port = 5432
	}
	host := config.Host
	if host == "" {
		host = "127.0.0.1"
	}
	address := net.JoinHostPort(host, strconv.Itoa(port))
	target := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(user, password),
		Host:     address,
		Path:     "/" + database,
		RawQuery: "sslmode=disable",
	}
	return target.String()
}
