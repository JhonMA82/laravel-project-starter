use laravel::db::AnyTransaction;

pub async fn migrate(tx: &mut AnyTransaction<'_>) -> laravel::Result<()> {
    tx.schema()
        .create("audit_events", |table| {
            table.id();
            table.big_integer("scope_id");
            table.big_integer("actor_id");
            table.string("action").length(64);
            table.string("resource").length(64);
            table.string("resource_id").length(100);
            table.string("correlation_id").length(36);
            table.string("outcome").length(16);
            table.text("changes");
            table.timestamp("occurred_at").use_current();
            table.index(["scope_id", "id"]);
            table.index(["scope_id", "resource", "resource_id"]);
            table.index(["scope_id", "actor_id", "id"]);
            table.index(["scope_id", "action", "id"]);
        })
        .await
}
