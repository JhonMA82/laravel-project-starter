use laravel::db::AnyTransaction;

#[cfg(feature = "tenancy")]
pub async fn migrate(tx: &mut AnyTransaction<'_>) -> laravel::Result<()> {
    tx.schema()
        .create("organizations", |table| {
            table.id();
            table.foreign_id("owner_id").references("users").restrict_on_delete();
            table.string("name").length(100);
            table.string("slug").length(80).unique();
            table.boolean("suspended").default(false);
            table.string("timezone").length(64).default("UTC");
            table.string("locale").length(16).default("es-MX");
            table.string("plan_key").length(32).default("starter");
            table.string("subscription_state").length(16).default("active");
            table.timestamp("period_ends_at").nullable();
            table.timestamps();
        })
        .await?;

    tx.schema()
        .create("organization_memberships", |table| {
            table
                .foreign_id("organization_id")
                .references("organizations")
                .cascade_on_delete();
            table.foreign_id("user_id").references("users").cascade_on_delete();
            table.timestamp("created_at").use_current();
            table.primary(["organization_id", "user_id"]);
            table.index(["user_id", "organization_id"]);
        })
        .await?;

    tx.schema()
        .create("organization_invitations", |table| {
            table.id();
            table
                .foreign_id("organization_id")
                .references("organizations")
                .cascade_on_delete();
            table.foreign_id("invited_by").references("users").restrict_on_delete();
            table.string("email").length(254);
            table.timestamp("expires_at");
            table.timestamp("accepted_at").nullable();
            table.timestamp("revoked_at").nullable();
            table.timestamp("created_at").use_current();
            table.index(["organization_id", "email"]);
        })
        .await?;

    tx.schema()
        .create("organization_usage", |table| {
            table
                .foreign_id("organization_id")
                .references("organizations")
                .cascade_on_delete();
            table.string("meter").length(32);
            table.big_integer("used").default(0);
            table.big_integer("capacity");
            table.primary(["organization_id", "meter"]);
        })
        .await
}

#[cfg(not(feature = "tenancy"))]
pub async fn migrate(_: &mut AnyTransaction<'_>) -> laravel::Result<()> {
    Ok(())
}
