use laravel::db;
use laravel::hash::Password;
use laravel::model::create;
use laravel::testing::prelude::*;

use app::models::User;
use app::starter::{access, tenancy::Scope};

#[laravel::test]
async fn spatie_roles_and_permissions_are_enforced(_app: Application) {
    access::bootstrap(
        "Admin",
        "admin@example.test",
        Password::from("a-very-long-temporary-password"),
    )
    .await
    .unwrap();

    let admin = User::query()
        .filter(User::email.eq("admin@example.test"))
        .first()
        .await
        .unwrap()
        .unwrap();
    assert!(
        access::allows(&admin, Scope::global(), "anything.at.all")
            .await
            .unwrap()
    );

    let member = create!(User {
        name: "Member",
        email: "member@example.test",
        password: "password"
    })
    .await
    .unwrap();

    let role_id = db::table("roles")
        .insert_get_id(
            db::values! {
                team_id: Option::<i64>::None,
                name: "Reader",
                guard_name: "web",
                created_at: laravel::now(),
                updated_at: laravel::now(),
            },
            "id",
        )
        .await
        .unwrap();
    db::query!("INSERT INTO permissions (name, guard_name, created_at, updated_at) VALUES ('documents.read', 'web', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)").insert().await.unwrap();
    let permission_id = db::query!("SELECT id FROM permissions WHERE name = 'documents.read' AND guard_name = 'web'")
        .scalar::<i64>()
        .await
        .unwrap()
        .unwrap();
    db::query!("INSERT INTO role_has_permissions (role_id, permission_id) VALUES ({role_id}, {permission_id})")
        .insert()
        .await
        .unwrap();
    db::query!("INSERT INTO model_has_roles (team_id, role_id, model_id, model_type) VALUES (0, {role_id}, {member.id}, 'user')")
        .insert()
        .await
        .unwrap();

    assert_eq!(
        access::permissions(&member, Scope::global()).await.unwrap(),
        vec!["documents.read".to_owned()]
    );
    assert!(
        access::allows(&member, Scope::global(), "documents.read")
            .await
            .unwrap()
    );
    assert!(
        !access::allows(&member, Scope::global(), "documents.delete")
            .await
            .unwrap()
    );

    // The package's own registrar checks the same Spatie tables.
    let registrar = laravel::resolve::<spatie_permission::Registrar<spatie_permission::TeamRole>>()
        .await
        .unwrap();
    let subject = registrar
        .user(spatie_permission::Subject::new("user", member.id, "web").for_team(0))
        .unwrap();
    assert!(subject.has_permission_to("documents.read").await.unwrap());
}

#[laravel::test]
async fn role_routes_create_assign_and_delete_spatie_grants(app: Application) {
    access::bootstrap(
        "Admin",
        "admin@example.test",
        Password::from("a-very-long-temporary-password"),
    )
    .await
    .unwrap();
    let member = create!(User {
        name: "Member",
        email: "member@example.test",
        password: "password"
    })
    .await
    .unwrap();

    let login = app
        .post("/login")
        .form(json!({
            "email": "admin@example.test",
            "password": "a-very-long-temporary-password"
        }))
        .await;
    login.assert_redirect_to("/dashboard");

    app.post("/admin/roles")
        .json(json!({"name": "Reader", "permissions": ["documents.read"]}))
        .with_cookies_from(&login)
        .await
        .assert_redirect();

    let role_id = db::query!("SELECT id FROM roles WHERE name = 'Reader' AND guard_name = 'web'")
        .scalar::<i64>()
        .await
        .unwrap()
        .unwrap();
    app.put(format!("/admin/users/{}/roles", member.id))
        .json(json!({"role_ids": [role_id]}))
        .with_cookies_from(&login)
        .await
        .assert_redirect();
    assert!(
        access::allows(&member, Scope::global(), "documents.read")
            .await
            .unwrap()
    );

    app.delete(format!("/admin/roles/{role_id}"))
        .with_cookies_from(&login)
        .await
        .assert_redirect();
    assert!(
        !access::allows(&member, Scope::global(), "documents.read")
            .await
            .unwrap()
    );
}

#[cfg(feature = "tenancy")]
#[laravel::test]
async fn tenant_roles_are_scoped_by_spatie_team_id(app: Application) {
    access::bootstrap(
        "Admin",
        "admin@example.test",
        Password::from("a-very-long-temporary-password"),
    )
    .await
    .unwrap();
    let admin = User::query()
        .filter(User::email.eq("admin@example.test"))
        .first()
        .await
        .unwrap()
        .unwrap();
    let member = create!(User {
        name: "Member",
        email: "member@example.test",
        password: "password"
    })
    .await
    .unwrap();

    let organization_id = db::table("organizations")
        .insert_get_id(
            db::values! {
                owner_id: admin.id,
                name: "Acme",
                slug: "acme",
                suspended: false,
                timezone: "UTC",
                locale: "es-MX",
                plan_key: "starter",
                subscription_state: "active",
                created_at: laravel::now(),
                updated_at: laravel::now(),
            },
            "id",
        )
        .await
        .unwrap();
    for user_id in [admin.id, member.id] {
        db::query!("INSERT INTO organization_memberships (organization_id, user_id, created_at) VALUES ({organization_id}, {user_id}, CURRENT_TIMESTAMP)")
            .insert()
            .await
            .unwrap();
    }

    let login = app
        .post("/login")
        .form(json!({
            "email": "admin@example.test",
            "password": "a-very-long-temporary-password"
        }))
        .await;
    login.assert_redirect_to("/dashboard");
    let switched = app
        .post("/organizations/switch")
        .json(json!({"organization_id": organization_id}))
        .with_cookies_from(&login)
        .await;
    switched.assert_redirect_to("/dashboard");

    app.post("/settings/roles")
        .json(json!({"name": "Tenant Reader", "permissions": ["documents.read"]}))
        .with_cookies_from(&switched)
        .await
        .assert_redirect();

    let role_id = db::query!("SELECT id FROM roles WHERE name = 'Tenant Reader' AND team_id = {organization_id}")
        .scalar::<i64>()
        .await
        .unwrap()
        .unwrap();
    app.put(format!("/settings/roles/members/{}", member.id))
        .json(json!({"role_ids": [role_id]}))
        .with_cookies_from(&switched)
        .await
        .assert_redirect();

    let assigned: i64 = db::query!("SELECT COUNT(*) FROM model_has_roles WHERE role_id = {role_id} AND model_id = {member.id} AND model_type = 'user' AND team_id = {organization_id}")
        .scalar::<i64>()
        .await
        .unwrap()
        .unwrap();
    assert_eq!(assigned, 1);

    app.delete(format!("/settings/roles/{role_id}"))
        .with_cookies_from(&switched)
        .await
        .assert_redirect();
    let remaining: i64 = db::query!("SELECT COUNT(*) FROM roles WHERE id = {role_id}")
        .scalar::<i64>()
        .await
        .unwrap()
        .unwrap();
    assert_eq!(remaining, 0);
}
