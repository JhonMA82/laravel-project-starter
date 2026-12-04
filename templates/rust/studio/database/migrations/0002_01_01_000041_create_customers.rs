use laravel::db::AnyTransaction;

pub async fn migrate(tx: &mut AnyTransaction<'_>) -> laravel::Result<()> {
    if !cfg!(feature = "customers") {
        return Ok(());
    }
    tx.schema().create("customers", |table| {
        table.id();
        table.big_integer("scope_id");
        table.string("name");
        table.string("email");
        table.string("status").length(12);
        table.timestamps();
        table.unique(["scope_id", "id"]);
        table.unique(["scope_id", "email"]);
        table.index(["scope_id", "status", "id"]);
    }).await?;
    tx.schema().create("customer_contacts", |table| {
        table.id();
        table.big_integer("scope_id");
        table.big_integer("customer_id");
        table.string("name").length(180);
        table.string("email").length(254);
        table.index(["scope_id", "customer_id", "id"]);
        table.foreign(["scope_id", "customer_id"]).references("customers", ["scope_id", "id"]).cascade_on_delete();
    }).await
}
