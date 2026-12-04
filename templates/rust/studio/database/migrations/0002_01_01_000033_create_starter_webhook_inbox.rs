use laravel::db::AnyTransaction;

pub async fn migrate(tx: &mut AnyTransaction<'_>) -> laravel::Result<()> {
    tx.schema()
        .create("starter_webhook_inbox", |table| {
            table.big_integer("scope_id");
            table.string("token_id").length(36);
            table.string("event_id").length(96);
            table.string("topic").length(96);
            table.string("body_sha256").length(64);
            table.timestamp("received_at");
            table.unique(["scope_id", "token_id", "event_id"]);
            table.index(["scope_id", "received_at"]);
        })
        .await
}
