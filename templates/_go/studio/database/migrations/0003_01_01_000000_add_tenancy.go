package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addTenancy(ctx context.Context) error {
	if err := schema.Alter(ctx, "starter_organizations", func(table *schema.Blueprint) {
		table.String("timezone").Length(64).Default("UTC")
		table.String("locale").Length(12).Default("en")
		table.String("plan_key").Length(20).Default("starter")
		table.String("subscription_state").Length(20).Default("active")
		table.Timestamp("period_ends_at").Nullable()
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "starter_invitations", func(table *schema.Blueprint) {
		table.Timestamp("expires_at").Nullable()
	}); err != nil {
		return err
	}

	for _, tableName := range []string{"starter_documents", "starter_notifications", "audit_events"} {
		if err := schema.Alter(ctx, tableName, func(table *schema.Blueprint) {
			table.BigInteger("organization_id").Default(int64(0)).Index()
		}); err != nil {
			return err
		}
	}
	return nil
}
