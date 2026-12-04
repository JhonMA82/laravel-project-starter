use laravel::db::AnyTransaction;

pub async fn migrate(tx: &mut AnyTransaction<'_>) -> laravel::Result<()> {
    tx.schema().alter("users", |table| {
        table.boolean("active").default(true);
        table.string("locale").length(12).default("es-MX");
        table.string("timezone").length(64).default("UTC");
    }).await?;

    spatie_permission::migrate(tx).await
}
