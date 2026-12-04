package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addOutgoingWebhooks(ctx context.Context) error {
	if err := schema.Create(ctx, "starter_webhook_endpoints", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("organization_id").Default(int64(0)).Index()
		table.String("url").Length(512)
		table.Text("secret")
		table.Boolean("active").Default(true)
		table.Timestamps()
	}); err != nil {
		return err
	}
	return schema.Create(ctx, "starter_webhook_deliveries", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("endpoint_id").References("starter_webhook_endpoints", "id").CascadeOnDelete()
		table.BigInteger("organization_id").Default(int64(0)).Index()
		table.String("event_id").Length(64)
		table.String("topic").Length(96)
		table.Text("payload")
		table.String("status").Length(24).Default("pending")
		table.Integer("attempts").Default(0)
		table.Timestamp("next_attempt_at").Nullable()
		table.Text("last_error").Default("")
		table.Timestamp("created_at").UseCurrent()
		table.Timestamp("delivered_at").Nullable()
		table.Index("endpoint_id")
	})
}
