use laravel::db::AnyTransaction;

pub async fn migrate(tx: &mut AnyTransaction<'_>) -> laravel::Result<()> {
    tx.schema()
        .create("two_factor_codes", |table| {
            table.id();
            table.big_integer("user_id");
            table.string("code_hash").length(255);
            table.timestamp("expires_at");
            table.timestamp("used_at").nullable();
            table.timestamp("created_at");
            table.index(["user_id", "created_at"]);
            table.foreign(["user_id"]).references("users", ["id"]).cascade_on_delete();
        })
        .await
}
