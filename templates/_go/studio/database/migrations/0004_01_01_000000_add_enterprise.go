package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addEnterprise(ctx context.Context) error {
	if err := schema.Alter(ctx, "starter_approvals", func(table *schema.Blueprint) {
		table.BigInteger("organization_id").Default(int64(0)).Index()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "starter_exports", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("organization_id").Default(int64(0)).Index()
		table.ForeignID("user_id").References("users", "id").CascadeOnDelete()
		table.String("resource").Length(64)
		table.String("status").Length(24).Default("queued")
		table.String("path").Length(512).Default("")
		table.BigInteger("row_count").Default(int64(0))
		table.Boolean("truncated").Default(false)
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "starter_api_tokens", func(table *schema.Blueprint) {
		table.BigInteger("organization_id").Default(int64(0)).Index()
		table.Text("signing_secret").Default("")
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "starter_webhook_inbox", func(table *schema.Blueprint) {
		table.BigInteger("organization_id").Default(int64(0)).Index()
		table.String("token_id").Length(36).Default("")
		table.String("event_id").Length(120).Default("")
		table.String("topic").Length(96).Default("")
		table.Timestamp("received_at").UseCurrent()
		table.Unique("token_id", "event_id")
	}); err != nil {
		return err
	}
	return nil
}
