use laravel::db::{self, AnyTransaction, Driver, sqlx::AssertSqlSafe};

// addPostgresRowLevelSecurity protects every existing table that carries a
// non-null scope_id column. The scan also covers resources generated before
// this migration; new generated resources call `tenancy::protect_postgres` in
// their own migration.
pub async fn migrate(tx: &mut AnyTransaction<'_>) -> laravel::Result<()> {
    if !matches!(tx.driver(), Driver::Postgres) {
        return Ok(());
    }
    let tables: Vec<String> = db::query!(
        tx,
        "select table_name from information_schema.columns \
         where table_schema = 'public' and column_name = 'scope_id' order by table_name"
    )
    .select_as::<String>()
    .await?;
    for table in tables {
        if table == "audit_events" {
            continue;
        }
        crate::starter::tenancy::protect_postgres(tx, &table).await?;
    }
    let scope = "coalesce(nullif(current_setting('app.scope_id', true), '')::bigint, 0)";
    for statement in [
        "alter table audit_events enable row level security".to_owned(),
        "alter table audit_events force row level security".to_owned(),
        "drop policy if exists tenant_read on audit_events".to_owned(),
        format!("create policy tenant_read on audit_events for select using (scope_id = {scope})"),
        "drop policy if exists tenant_insert on audit_events".to_owned(),
        "create policy tenant_insert on audit_events for insert with check (true)".to_owned(),
    ] {
        tx.query(AssertSqlSafe(statement)).insert().await?;
    }
    Ok(())
}
