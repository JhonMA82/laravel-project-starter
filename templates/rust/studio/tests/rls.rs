use laravel::db::{self, Driver, sqlx::AssertSqlSafe};
use laravel::model::create;
use laravel::testing::prelude::*;
use uuid::Uuid;

use app::models::User;
use app::starter::tenancy;

async fn count_as(bypasses: bool, role: &str, scope: i64, table: &str) -> laravel::Result<u64> {
    db::transaction(async |tx| {
        if bypasses {
            tx.query(AssertSqlSafe(format!("set local role {role}")))
                .insert()
                .await?;
        }
        let scope = scope.to_string();
        db::query!(tx, "select set_config('app.scope_id', {scope}, true)")
            .scalar::<String>()
            .await?;
        let count = db::table(table).count().await?;
        if bypasses {
            tx.query(AssertSqlSafe("reset role".to_owned())).insert().await?;
        }
        Ok(count)
    })
    .await
}

#[laravel::test]
async fn postgres_row_level_security_isolates_scoped_tables(_app: Application) -> laravel::Result<()> {
    if !tenancy::enabled() {
        return Ok(());
    }
    let connection = db::default_connection()?;
    if connection.driver() != Driver::Postgres {
        return Ok(());
    }
    // A restricted test connection (the migrator used by `lps verify`) is
    // subject to FORCE RLS and needs no probe role. A superuser bypasses every
    // policy, so that case creates a non-owner probe role.
    let bypasses = connection
        .query(AssertSqlSafe(
            "select r.rolsuper or r.rolbypassrls from pg_roles r where r.rolname = current_user".to_owned(),
        ))
        .scalar::<bool>()
        .await?
        .unwrap_or(false);

    let alpha_user = create!(User {
        name: "RLS Alpha",
        email: "rls-alpha@example.test",
        password: "password"
    })
    .await?;
    let bravo_user = create!(User {
        name: "RLS Bravo",
        email: "rls-bravo@example.test",
        password: "password"
    })
    .await?;
    let alpha = db::table("organizations")
        .insert_get_id(
            db::values! {
                owner_id: alpha_user.id,
                name: "RLS Alpha",
                slug: "rls-alpha",
                suspended: false,
                timezone: "UTC",
                locale: "en",
                plan_key: "starter",
                subscription_state: "active",
                created_at: laravel::now(),
                updated_at: laravel::now(),
            },
            "id",
        )
        .await?;
    let bravo = db::table("organizations")
        .insert_get_id(
            db::values! {
                owner_id: bravo_user.id,
                name: "RLS Bravo",
                slug: "rls-bravo",
                suspended: false,
                timezone: "UTC",
                locale: "en",
                plan_key: "starter",
                subscription_state: "active",
                created_at: laravel::now(),
                updated_at: laravel::now(),
            },
            "id",
        )
        .await?;

    db::transaction(async |tx| {
        tenancy::set_database_scope(tx, alpha).await?;
        for (scope, uploader, filename) in [
            (alpha, alpha_user.id, "alpha.pdf"),
            (alpha, alpha_user.id, "alpha-2.pdf"),
        ] {
            db::table("starter_documents")
                .insert(db::values! {
                    id: Uuid::new_v4().to_string(),
                    scope_id: scope,
                    uploader_id: uploader,
                    filename: filename,
                    mime: "application/pdf",
                    size_bytes: 1_i64,
                    disk: "local",
                    object_key: filename,
                    status: "stored",
                    created_at: laravel::now(),
                    updated_at: laravel::now(),
                })
                .await?;
        }
        Ok(())
    })
    .await?;
    db::transaction(async |tx| {
        tenancy::set_database_scope(tx, bravo).await?;
        db::table("starter_documents")
            .insert(db::values! {
                id: Uuid::new_v4().to_string(),
                scope_id: bravo,
                uploader_id: bravo_user.id,
                filename: "bravo.pdf",
                mime: "application/pdf",
                size_bytes: 1_i64,
                disk: "local",
                object_key: "bravo.pdf",
                status: "stored",
                created_at: laravel::now(),
                updated_at: laravel::now(),
            })
            .await?;
        Ok(())
    })
    .await?;
    for (scope, requester, title) in [
        (alpha, alpha_user.id, "Alpha approval"),
        (bravo, bravo_user.id, "Bravo approval"),
    ] {
        db::transaction(async |tx| {
            tenancy::set_database_scope(tx, scope).await?;
            db::table("starter_approvals")
                .insert(db::values! {
                    id: Uuid::new_v4().to_string(),
                    scope_id: scope,
                    requester_id: requester,
                    title: title,
                    status: "pending",
                    created_at: laravel::now(),
                    updated_at: laravel::now(),
                })
                .await?;
            Ok(())
        })
        .await?;
    }
    for (scope, actor) in [(alpha, alpha_user.id), (bravo, bravo_user.id)] {
        db::transaction(async |tx| {
            tenancy::set_database_scope(tx, scope).await?;
            db::table("audit_events")
                .insert(db::values! {
                    scope_id: scope,
                    actor_id: actor,
                    action: "rls.test",
                    resource: "document",
                    resource_id: "0",
                    correlation_id: "rls",
                    outcome: "success",
                    changes: "{}",
                    occurred_at: laravel::now(),
                })
                .await?;
            Ok(())
        })
        .await?;
    }

    let mut role = String::new();
    if bypasses {
        role = format!("lps_rls_{}", Uuid::new_v4().simple());
        if connection
            .query(AssertSqlSafe(format!("create role {role} nologin")))
            .insert()
            .await
            .is_err()
        {
            eprintln!("skipping RLS probe: the test database cannot create a role");
            return Ok(());
        }
        connection
            .query(AssertSqlSafe(format!(
                "grant select, insert on starter_documents, starter_notifications, audit_events, \
                 starter_approvals to {role}"
            )))
            .insert()
            .await?;
    }

    assert_eq!(count_as(bypasses, &role, alpha, "starter_documents").await?, 2);
    assert_eq!(count_as(bypasses, &role, bravo, "starter_documents").await?, 1);
    assert_eq!(count_as(bypasses, &role, alpha, "starter_approvals").await?, 1);
    assert_eq!(count_as(bypasses, &role, bravo, "starter_approvals").await?, 1);
    assert_eq!(count_as(bypasses, &role, alpha, "audit_events").await?, 1);
    assert_eq!(count_as(bypasses, &role, 0, "starter_documents").await?, 0);

    let cross = db::transaction(async |tx| {
        if bypasses {
            tx.query(AssertSqlSafe(format!("set local role {role}")))
                .insert()
                .await?;
        }
        tenancy::set_database_scope(tx, alpha).await?;
        db::table("starter_documents")
            .insert(db::values! {
                id: Uuid::new_v4().to_string(),
                scope_id: bravo,
                uploader_id: bravo_user.id,
                filename: "cross-tenant.pdf",
                mime: "application/pdf",
                size_bytes: 1_i64,
                disk: "local",
                object_key: "cross-tenant.pdf",
                status: "stored",
                created_at: laravel::now(),
                updated_at: laravel::now(),
            })
            .await
    })
    .await;
    assert!(cross.is_err(), "cross-tenant document insert succeeded under RLS");

    db::transaction(async |tx| {
        tenancy::set_database_scope(tx, alpha).await?;
        let value = db::query!(tx, "select current_setting('app.scope_id', true)")
            .scalar::<String>()
            .await?;
        assert_eq!(value.as_deref(), Some(alpha.to_string().as_str()));
        Ok(())
    })
    .await?;
    // The test harness keeps an outer transaction open, so SET LOCAL survives the
    // nested savepoint until that transaction ends. Production requests use the
    // middleware transaction as the root; PostgreSQL clears the setting at commit,
    // which the session-level evidence reproduces with a real transaction boundary.
    Ok(())
}
