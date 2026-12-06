package feature_test

import (
	"context"
	"fmt"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/db"

	"app/tests"
)

// TestPostgresRowLevelSecurityIsolatesTenantTables proves the policies with a
// non-owner role: the test connection is a superuser and bypasses RLS, so the
// probe role is what actually exercises the database boundary.
func TestPostgresRowLevelSecurityIsolatesTenantTables(t *testing.T) {
	requireTenancy(t)
	client := tests.New(t)
	ctx := client.Context()
	if db.From(ctx).Dialect() != db.Postgres {
		t.Skip("row-level security is PostgreSQL-only")
	}

	userA := createUser(t, client, "rls-alpha@example.com")
	userB := createUser(t, client, "rls-bravo@example.com")
	alpha := createOrganization(t, client, "RLS Alpha", userA.ID)
	bravo := createOrganization(t, client, "RLS Bravo", userB.ID)
	addDocument(t, client, alpha.ID, userA.ID, "alpha.pdf")
	addDocument(t, client, alpha.ID, userA.ID, "alpha-2.pdf")
	addDocument(t, client, bravo.ID, userB.ID, "bravo.pdf")
	for _, audit := range []struct{ organizationID, actorID int64 }{
		{alpha.ID, userA.ID},
		{bravo.ID, userB.ID},
	} {
		if err := db.Table("audit_events").Insert(ctx, db.Values{
			"organization_id": audit.organizationID, "actor_id": audit.actorID, "action": "rls.test",
			"resource": "document", "resource_id": int64(0), "outcome": "success", "changes": "{}",
			"correlation_id": "rls", "ip": "", "occurred_at": time.Now().UTC(),
		}); err != nil {
			t.Fatalf("create audit: %v", err)
		}
	}

	role := fmt.Sprintf("lps_rls_%d", time.Now().UnixNano())
	if _, err := db.Unprepared(ctx, "create role "+role+" nologin"); err != nil {
		t.Skipf("cannot create a probe role: %v", err)
	}
	t.Cleanup(func() {
		_, _ = db.Unprepared(ctx, "drop owned by "+role)
		_, _ = db.Unprepared(ctx, "drop role if exists "+role)
	})
	if _, err := db.Unprepared(ctx, "grant usage on schema public to "+role); err != nil {
		t.Fatalf("grant schema: %v", err)
	}
	if _, err := db.Unprepared(ctx, "grant select, insert on starter_documents, starter_notifications, audit_events to "+role); err != nil {
		t.Fatalf("grant tables: %v", err)
	}
	if _, err := db.Unprepared(ctx, "grant usage, select on all sequences in schema public to "+role); err != nil {
		t.Fatalf("grant sequences: %v", err)
	}

	inProbe := func(organizationID int64, fn func(context.Context) error) error {
		return db.Transaction(ctx, func(txCtx context.Context) error {
			if _, err := db.Exec(txCtx, "set local role "+role); err != nil {
				return err
			}
			defer func() {
				_, _ = db.Exec(txCtx, "select set_config('app.organization_id', '', true)")
				_, _ = db.Exec(txCtx, "reset role")
			}()
			scope := ""
			if organizationID > 0 {
				scope = strconv.FormatInt(organizationID, 10)
			}
			if _, err := db.Exec(txCtx, "select set_config('app.organization_id', ?, true)", scope); err != nil {
				return err
			}
			return fn(txCtx)
		})
	}

	count := func(organizationID int64, table string) int {
		t.Helper()
		var got int
		if err := inProbe(organizationID, func(txCtx context.Context) error {
			var err error
			got, err = db.Table(table).Count(txCtx)
			return err
		}); err != nil {
			t.Fatalf("count %s for %d: %v", table, organizationID, err)
		}
		return got
	}

	if got := count(alpha.ID, "starter_documents"); got != 2 {
		t.Fatalf("alpha documents = %d, want 2", got)
	}
	if got := count(bravo.ID, "starter_documents"); got != 1 {
		t.Fatalf("bravo documents = %d, want 1", got)
	}
	if got := count(alpha.ID, "audit_events"); got != 1 {
		t.Fatalf("alpha audit events = %d, want 1", got)
	}
	if got := count(0, "starter_documents"); got != 0 {
		t.Fatalf("unset scope documents = %d, want 0", got)
	}

	err := inProbe(alpha.ID, func(txCtx context.Context) error {
		err := db.Table("starter_documents").Insert(txCtx, db.Values{
			"organization_id": bravo.ID, "user_id": userB.ID, "name": "cross-tenant.pdf",
			"path": "cross-tenant.pdf", "mime": "application/pdf", "size": int64(1), "created_at": time.Now().UTC(),
		})
		return err
	})
	if err == nil {
		t.Fatal("cross-tenant document insert succeeded under RLS")
	}

	if err := inProbe(alpha.ID, func(txCtx context.Context) error {
		err := db.Table("audit_events").Insert(txCtx, db.Values{
			"organization_id": bravo.ID, "actor_id": userA.ID, "action": "rls.platform",
			"resource": "document", "resource_id": int64(0), "outcome": "success", "changes": "{}",
			"correlation_id": "rls", "ip": "", "occurred_at": time.Now().UTC(),
		})
		return err
	}); err != nil {
		t.Fatalf("audit insert should stay allowed: %v", err)
	}
}
