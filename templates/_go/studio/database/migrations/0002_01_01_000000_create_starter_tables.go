package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createStarterTables(ctx context.Context) error {
	if err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Boolean("active").Default(true)
		table.String("locale").Length(12).Default("en")
		table.String("timezone").Length(64).Default("UTC")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "access_roles", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Length(80).Unique()
		table.Boolean("protected").Default(false)
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "access_permissions", func(table *schema.Blueprint) {
		table.ForeignID("role_id").References("access_roles", "id").CascadeOnDelete()
		table.String("permission").Length(96)
		table.Primary("role_id", "permission")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "access_assignments", func(table *schema.Blueprint) {
		table.ForeignID("role_id").References("access_roles", "id").CascadeOnDelete()
		table.ForeignID("user_id").References("users", "id").CascadeOnDelete()
		table.Primary("role_id", "user_id")
		table.Index("user_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "audit_events", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("actor_id").Default(int64(0))
		table.String("action").Length(96)
		table.String("resource").Length(96)
		table.BigInteger("resource_id").Default(int64(0))
		table.String("outcome").Length(32)
		table.Text("changes").Default("")
		table.String("correlation_id").Length(64).Default("")
		table.String("ip").Length(64).Default("")
		table.Timestamp("occurred_at").UseCurrent()
		table.Index("actor_id")
		table.Index("resource", "resource_id")
		table.Index("occurred_at")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "starter_notifications", func(table *schema.Blueprint) {
		table.String("id").Length(36).Primary()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("title").Length(160)
		table.Text("body")
		table.String("category").Length(32).Default("general")
		table.Timestamp("read_at").Nullable()
		table.Timestamp("created_at").UseCurrent()
		table.Index("user_id", "read_at")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "starter_documents", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("name").Length(255)
		table.String("path").Length(512)
		table.String("mime").Length(120)
		table.BigInteger("size")
		table.Timestamp("created_at").UseCurrent()
		table.Index("user_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "starter_api_tokens", func(table *schema.Blueprint) {
		table.String("id").Length(36).Primary()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("label").Length(100)
		table.String("purpose").Length(40)
		table.String("token_hash").Length(64)
		table.Timestamp("expires_at")
		table.Timestamp("revoked_at").Nullable()
		table.Timestamp("created_at").UseCurrent()
		table.Index("user_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "starter_preferences", func(table *schema.Blueprint) {
		table.ForeignID("user_id").Primary().Constrained().CascadeOnDelete()
		table.String("theme").Length(12).Default("system")
		table.String("locale").Length(12).Default("en")
		table.String("timezone").Length(64).Default("UTC")
		table.Boolean("email_notifications").Default(true)
		table.Timestamp("updated_at").UseCurrent()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "starter_organizations", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Length(120)
		table.String("slug").Length(80).Unique()
		table.ForeignID("owner_id").References("users", "id").CascadeOnDelete()
		table.Boolean("suspended").Default(false)
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "starter_memberships", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("organization_id").References("starter_organizations", "id").CascadeOnDelete()
		table.ForeignID("user_id").References("users", "id").CascadeOnDelete()
		table.String("role").Length(24).Default("member")
		table.Timestamp("created_at").UseCurrent()
		table.Unique("organization_id", "user_id")
		table.Index("user_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "starter_invitations", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("organization_id").References("starter_organizations", "id").CascadeOnDelete()
		table.String("email").Length(255)
		table.String("token").Length(64).Unique()
		table.Timestamp("accepted_at").Nullable()
		table.Timestamp("created_at").UseCurrent()
		table.Index("organization_id", "email")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "starter_approvals", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("requested_by").References("users", "id").CascadeOnDelete()
		table.String("subject").Length(160)
		table.String("status").Length(24).Default("pending")
		table.BigInteger("decision_by").Nullable()
		table.Timestamp("decided_at").Nullable()
		table.Timestamp("created_at").UseCurrent()
		table.Index("status")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "starter_webhook_inbox", func(table *schema.Blueprint) {
		table.ID()
		table.String("event").Length(96)
		table.Text("payload")
		table.String("signature").Length(128)
		table.Timestamp("processed_at").Nullable()
		table.Timestamp("created_at").UseCurrent()
		table.Unique("event", "signature")
	})
}
