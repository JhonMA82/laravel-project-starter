use laravel::db::AnyTransaction;

pub async fn migrate(tx: &mut AnyTransaction<'_>) -> laravel::Result<()> {
    tx.schema().alter("users", |table| {
        table.boolean("active").default(true);
        table.string("locale").length(12).default("es-MX");
        table.string("timezone").length(64).default("UTC");
    }).await?;

    tx.schema().create("access_roles", |table| {
        table.id();
        table.big_integer("scope_key");
        table.string("name").length(80);
        table.unique(["scope_key", "name"]);
        table.unique(["scope_key", "id"]);
    }).await?;

    tx.schema().create("access_permissions", |table| {
        table.big_integer("role_id").references("access_roles").cascade_on_delete();
        table.string("permission").length(96);
        table.primary(["role_id", "permission"]);
    }).await?;

    tx.schema().create("access_assignments", |table| {
        table.big_integer("scope_key");
        table.big_integer("role_id");
        table.big_integer("user_id").references("users").cascade_on_delete();
        table.primary(["scope_key", "role_id", "user_id"]);
        table.index(["scope_key", "user_id"]);
        table.foreign(["scope_key", "role_id"]).references("access_roles", ["scope_key", "id"]).cascade_on_delete();
    }).await
}
