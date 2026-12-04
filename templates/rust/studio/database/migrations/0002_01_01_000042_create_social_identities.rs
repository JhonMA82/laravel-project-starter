use laravel::db::AnyTransaction;

pub async fn migrate(tx: &mut AnyTransaction<'_>) -> laravel::Result<()> {
    tx.schema()
        .create("social_identities", |table| {
            table.id();
            table.big_integer("user_id");
            table.string("provider").length(32);
            table.string("provider_id").length(191);
            table.timestamps();
            table.unique(["provider", "provider_id"]);
            table.unique(["user_id", "provider"]);
            table.foreign(["user_id"]).references("users", ["id"]).cascade_on_delete();
        })
        .await
}
