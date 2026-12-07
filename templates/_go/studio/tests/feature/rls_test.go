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

// TestPostgresRowLevelSecurityIsolatesTenantTables proves the policies with the
// connection under test. A superuser or BYPASSRLS connection bypasses RLS, so
// that case creates a non-owner probe role; a restricted connection (the
// migrator used by `lps verify`) is subject to FORCE RLS directly.
func TestPostgresRowLevelSecurityIsolatesTenantTables(t *testing.T) {
	requireTenancy(t)
	client := tests.New(t)
	ctx := client.Context()
	if db.From(ctx).Dialect() != db.Postgres {
		t.Skip("row-level security is PostgreSQL-only")
	}

	// A restricted test connection is subject to RLS, so fixtures must run
	// under the tenant they belong to. The setting is local to the test
	// transaction and never leaks to the runtime pool.
	setTenant := func(organizationID int64) {
		t.Helper()
		if _, err := db.Exec(ctx, "select set_config('app.organization_id', ?, true)", strconv.FormatInt(organizationID, 10)); err != nil {
			t.Fatalf("set tenant %d: %v", organizationID, err)
		}
	}

	userA := createUser(t, client, "rls-alpha@example.com")
	userB := createUser(t, client, "rls-bravo@example.com")
	alpha := createOrganization(t, client, "RLS Alpha", userA.ID)
	bravo := createOrganization(t, client, "RLS Bravo", userB.ID)
	setTenant(alpha.ID)
	addDocument(t, client, alpha.ID, userA.ID, "alpha.pdf")
	addDocument(t, client, alpha.ID, userA.ID, "alpha-2.pdf")
	setTenant(bravo.ID)
	addDocument(t, client, bravo.ID, userB.ID, "bravo.pdf")
	for _, audit := range []struct{ organizationID, actorID int64 }{
		{alpha.ID, userA.ID},
		{bravo.ID, userB.ID},
	} {
		setTenant(audit.organizationID)
		if err := db.Table("audit_events").Insert(ctx, db.Values{
			"organization_id": audit.organizationID, "actor_id": audit.actorID, "action": "rls.test",
			"resource": "document", "resource_id": int64(0), "outcome": "success", "changes": "{}",
			"correlation_id": "rls", "ip": "", "occurred_at": time.Now().UTC(),
		}); err != nil {
			t.Fatalf("create audit: %v", err)
		}
	}

	now := time.Now().UTC()
	type orgFixture struct {
		organizationID int64
		userID         int64
		suffix         string
	}
	tenantRows := func(f orgFixture, endpointID int64) map[string]db.Values {
		return map[string]db.Values{
			"starter_approvals": {
				"organization_id": f.organizationID, "requested_by": f.userID,
				"subject": "rls approval " + f.suffix, "status": "pending", "created_at": now,
			},
			"starter_exports": {
				"organization_id": f.organizationID, "user_id": f.userID,
				"resource": "documents", "status": "completed", "path": "",
				"row_count": int64(0), "truncated": false, "created_at": now, "updated_at": now,
			},
			"starter_webhook_deliveries": {
				"endpoint_id": endpointID, "organization_id": f.organizationID,
				"event_id": "delivery-" + f.suffix, "topic": "rls.test", "payload": "{}",
				"status": "delivered", "attempts": int64(1), "last_error": "", "created_at": now,
			},
			"starter_webhook_inbox": {
				"organization_id": f.organizationID, "token_id": "token-" + f.suffix,
				"event_id": "inbox-" + f.suffix, "topic": "rls.test", "event": "rls.test",
				"payload": "{}", "signature": "sig-" + f.suffix, "received_at": now, "created_at": now,
			},
		}
	}
	fixtures := []orgFixture{{alpha.ID, userA.ID, "alpha"}, {bravo.ID, userB.ID, "bravo"}}
	rows := make(map[string]map[string]db.Values, len(fixtures))
	for _, f := range fixtures {
		setTenant(f.organizationID)
		endpointID, err := db.Table("starter_webhook_endpoints").InsertGetID(ctx, db.Values{
			"organization_id": f.organizationID, "url": "https://" + f.suffix + ".example.test/hook",
			"secret": "secret-" + f.suffix, "active": true, "created_at": now, "updated_at": now,
		})
		if err != nil {
			t.Fatalf("create %s webhook endpoint: %v", f.suffix, err)
		}
		rows[f.suffix] = tenantRows(f, endpointID)
		for table, values := range rows[f.suffix] {
			if err := db.Table(table).Insert(ctx, values); err != nil {
				t.Fatalf("create %s %s: %v", f.suffix, table, err)
			}
		}
	}

	bypasses, err := db.SelectOne[bool](ctx, "select r.rolsuper or r.rolbypassrls from pg_roles r where r.rolname = current_user")
	if err != nil {
		t.Fatalf("read the connection role: %v", err)
	}
	probeRole := ""
	if bypasses {
		probeRole = fmt.Sprintf("lps_rls_%d", time.Now().UnixNano())
		if _, err := db.Unprepared(ctx, "create role "+probeRole+" nologin"); err != nil {
			t.Skipf("cannot create a probe role for the superuser test connection: %v", err)
		}
		t.Cleanup(func() {
			_, _ = db.Unprepared(ctx, "drop owned by "+probeRole)
			_, _ = db.Unprepared(ctx, "drop role if exists "+probeRole)
		})
		if _, err := db.Unprepared(ctx, "grant usage on schema public to "+probeRole); err != nil {
			t.Fatalf("grant schema: %v", err)
		}
		if _, err := db.Unprepared(ctx, "grant select, insert on starter_documents, starter_notifications, audit_events, starter_approvals, starter_exports, starter_webhook_inbox, starter_webhook_endpoints, starter_webhook_deliveries to "+probeRole); err != nil {
			t.Fatalf("grant tables: %v", err)
		}
		if _, err := db.Unprepared(ctx, "grant usage, select on all sequences in schema public to "+probeRole); err != nil {
			t.Fatalf("grant sequences: %v", err)
		}
	}

	inProbe := func(organizationID int64, fn func(context.Context) error) error {
		return db.Transaction(ctx, func(txCtx context.Context) error {
			if probeRole != "" {
				if _, err := db.Exec(txCtx, "set local role "+probeRole); err != nil {
					return err
				}
				defer func() {
					_, _ = db.Exec(txCtx, "select set_config('app.organization_id', '', true)")
					_, _ = db.Exec(txCtx, "reset role")
				}()
			}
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
	for _, table := range []string{
		"starter_approvals", "starter_exports", "starter_webhook_endpoints",
		"starter_webhook_deliveries", "starter_webhook_inbox",
	} {
		if got := count(alpha.ID, table); got != 1 {
			t.Fatalf("alpha %s = %d, want 1", table, got)
		}
		if got := count(bravo.ID, table); got != 1 {
			t.Fatalf("bravo %s = %d, want 1", table, got)
		}
	}
	if got := count(0, "starter_approvals"); got != 0 {
		t.Fatalf("unset scope approvals = %d, want 0", got)
	}

	err = inProbe(alpha.ID, func(txCtx context.Context) error {
		err := db.Table("starter_documents").Insert(txCtx, db.Values{
			"organization_id": bravo.ID, "user_id": userB.ID, "name": "cross-tenant.pdf",
			"path": "cross-tenant.pdf", "mime": "application/pdf", "size": int64(1), "created_at": time.Now().UTC(),
		})
		return err
	})
	if err == nil {
		t.Fatal("cross-tenant document insert succeeded under RLS")
	}

	nonce := strconv.FormatInt(time.Now().UnixNano(), 10)
	for table, values := range rows["bravo"] {
		values := values
		switch table {
		case "starter_webhook_deliveries":
			values["event_id"] = "cross-" + nonce
		case "starter_webhook_inbox":
			values["token_id"] = "cross-" + nonce
			values["event_id"] = "cross-" + nonce
			values["signature"] = "cross-" + nonce
		}
		if err := inProbe(alpha.ID, func(txCtx context.Context) error {
			return db.Table(table).Insert(txCtx, values)
		}); err == nil {
			t.Fatalf("cross-tenant %s insert succeeded under RLS", table)
		}
	}
	if err := inProbe(alpha.ID, func(txCtx context.Context) error {
		_, err := db.Table("starter_webhook_endpoints").InsertGetID(txCtx, db.Values{
			"organization_id": bravo.ID, "url": "https://cross-" + nonce + ".example.test/hook",
			"secret": "cross", "active": true, "created_at": now, "updated_at": now,
		})
		return err
	}); err == nil {
		t.Fatal("cross-tenant webhook endpoint insert succeeded under RLS")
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
