use laravel::db::AnyTransaction;

pub async fn migrate(tx: &mut AnyTransaction<'_>) -> laravel::Result<()> {
    tx.schema()
        .create("starter_notifications", |table| {
            table.string("id").length(36).primary();
            table.big_integer("scope_id");
            table.big_integer("recipient_id");
            table.string("event_key");
            table.string("title");
            table.text("body");
            table.timestamp("created_at");
            table.timestamp("read_at").nullable();
            table.timestamp("mail_sent_at").nullable();
            table.timestamp("delivered_at").nullable();
            table.timestamp("lease_until").nullable();
            table.unique(["scope_id", "recipient_id", "event_key"]);
            table.index(["scope_id", "recipient_id", "read_at"]);
            table.index(["delivered_at", "lease_until"]);
        })
        .await?;
    tx.schema()
        .create("starter_notification_preferences", |table| {
            table.big_integer("user_id").primary();
            table.boolean("email_enabled").default(false);
            table.foreign("user_id").references("users", ["id"]).cascade_on_delete();
        })
        .await
}
