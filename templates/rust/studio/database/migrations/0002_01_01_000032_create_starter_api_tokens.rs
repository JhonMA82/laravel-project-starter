use laravel::db::AnyTransaction;

pub async fn migrate(tx: &mut AnyTransaction<'_>) -> laravel::Result<()> {
    tx.schema()
        .create("starter_api_tokens", |table| {
            table.string("id").length(36).primary();
            table.big_integer("scope_id");
            table.big_integer("owner_id");
            table.string("label");
            table.string("purpose");
            table.string("token_hash").length(64).nullable();
            table.text("signing_key").nullable();
            table.timestamp("created_at");
            table.timestamp("expires_at");
            table.timestamp("revoked_at").nullable();
            table.foreign("owner_id").references("users", ["id"]).cascade_on_delete();
            table.index(["scope_id", "owner_id"]);
        })
        .await
}
