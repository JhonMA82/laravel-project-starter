package migrations

import (
	"context"
	"fmt"

	"go.laravel.com/db"
)

// addEnterprisePostgresRowLevelSecurity extends the PostgreSQL tenant boundary
// to the enterprise tables created by earlier migrations. It is a separate,
// forward-only migration so applications generated before this cut receive the
// policies when they run pending migrations.
//
// starter_api_tokens stays outside RLS: bearer and webhook requests must look up
// the token before the organization is known. The unguessable token hash scopes
// that lookup, and the row only supplies the tenant for the queries that follow.
func addEnterprisePostgresRowLevelSecurity(ctx context.Context) error {
	if db.From(ctx).Dialect() != db.Postgres {
		return nil
	}
	scope := "coalesce(nullif(current_setting('app.organization_id', true), '')::bigint, 0)"
	for _, table := range []string{
		"starter_approvals",
		"starter_exports",
		"starter_webhook_inbox",
		"starter_webhook_endpoints",
		"starter_webhook_deliveries",
	} {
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
	return nil
}
