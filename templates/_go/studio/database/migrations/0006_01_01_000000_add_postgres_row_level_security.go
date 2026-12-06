package migrations

import (
	"context"
	"fmt"

	"go.laravel.com/db"
)

// addPostgresRowLevelSecurity enables PostgreSQL row-level security on the
// tenant-owned tables. The active organization travels in the
// app.organization_id setting, which tenant.WithDBTenant sets transaction-local;
// an unset setting means the global scope 0.
//
// audit_events keeps its append-only contract: reads are tenant-scoped, while
// inserts stay open because platform actions and organization switches audit an
// organization other than the active one.
func addPostgresRowLevelSecurity(ctx context.Context) error {
	if db.From(ctx).Dialect() != db.Postgres {
		return nil
	}
	scope := "coalesce(nullif(current_setting('app.organization_id', true), '')::bigint, 0)"
	for _, table := range []string{"starter_documents", "starter_notifications"} {
		if _, err := db.Unprepared(ctx, fmt.Sprintf(`
			alter table %[1]s enable row level security;
			alter table %[1]s force row level security;
			drop policy if exists tenant_isolation on %[1]s;
			create policy tenant_isolation on %[1]s
				using (organization_id = %[2]s)
				with check (organization_id = %[2]s);
		`, table, scope)); err != nil {
			return fmt.Errorf("row-level security on %s: %w", table, err)
		}
	}
	if _, err := db.Unprepared(ctx, fmt.Sprintf(`
		alter table audit_events enable row level security;
		alter table audit_events force row level security;
		drop policy if exists tenant_read on audit_events;
		create policy tenant_read on audit_events for select
			using (organization_id = %[1]s);
		drop policy if exists tenant_insert on audit_events;
		create policy tenant_insert on audit_events for insert with check (true);
	`, scope)); err != nil {
		return fmt.Errorf("row-level security on audit_events: %w", err)
	}
	return nil
}
