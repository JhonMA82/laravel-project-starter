use laravel::db::AnyTransaction;

pub async fn migrate(tx: &mut AnyTransaction<'_>) -> laravel::Result<()> {
    tx.schema()
        .create("starter_preferences", |table| {
            table.big_integer("user_id").primary();
            table.string("theme").length(12);
            table.string("locale").length(16);
            table.string("timezone").length(64);
            table.foreign(["user_id"]).references("users", ["id"]);
        })
        .await
}
