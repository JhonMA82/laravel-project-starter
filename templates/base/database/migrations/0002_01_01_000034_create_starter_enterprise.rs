use laravel::db::AnyTransaction;

pub async fn migrate(tx: &mut AnyTransaction<'_>) -> laravel::Result<()> {
    tx.schema()
        .create("starter_approvals", |table| {
            table.string("id").length(36).primary();
            table.big_integer("scope_id");
            table.big_integer("requester_id");
            table.big_integer("reviewer_id").nullable();
            table.string("title");
            table.string("status");
            table.string("decision").nullable();
            table.string("run_id").length(36).nullable();
            table.timestamps();
            table.index(["scope_id", "created_at"]);
            table.index(["status", "updated_at"]);
        })
        .await?;
    tx.schema()
        .create("starter_exports", |table| {
            table.string("id").length(36).primary();
            table.big_integer("scope_id");
            table.big_integer("actor_id");
            table.string("status");
            table.string("resource");
            table.string("disk");
            table.string("object_key");
            table.big_integer("row_count").nullable();
            table.boolean("truncated").default(false);
            table.timestamp("lease_until").nullable();
            table.timestamps();
            table.index(["scope_id", "actor_id", "created_at"]);
            table.index(["status", "updated_at"]);
        })
        .await
}
