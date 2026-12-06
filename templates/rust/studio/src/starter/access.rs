use std::collections::{BTreeMap, BTreeSet};

use laravel::auth::{Access, Authenticate, Passwords, policy};
use laravel::db::{self, AnyTransaction, col};
use laravel::hash::Password;
use laravel::http::middleware::Throttle;
use laravel::inertia::{self, Page, props};
use laravel::model::{create, update};
use laravel::prelude::*;
use laravel::validation::InvalidInput;
use serde::Serialize;

use crate::models::User;
#[cfg(feature = "tenancy")]
use crate::starter::tenancy;
use crate::starter::{account, audit, tenancy::Scope};

const PLATFORM_ADMIN: &str = "Platform administrator";
const WILDCARD: &str = "*";

pub fn routes(route: &mut Router) {
    route
        .middleware(Authenticate)
        .middleware(account::require_verified)
        .group(|route| {
            route.get("/admin/users", users);
            route
                .post("/admin/users", create_user)
                .middleware(Throttle::per_minute(20).bucket("user-invitations"));
            route.patch("/admin/users/{id}", update_user);
            route.put("/admin/users/{id}/roles", update_user_roles);
            route.get("/admin/roles", global_roles);
            route.post("/admin/roles", create_global_role);
            route.patch("/admin/roles/{id}", update_global_role);
            route.delete("/admin/roles/{id}", delete_global_role);

            #[cfg(feature = "tenancy")]
            {
                route.get("/settings/roles", tenant_roles);
                route.post("/settings/roles", create_tenant_role);
                route.patch("/settings/roles/{id}", update_tenant_role);
                route.delete("/settings/roles/{id}", delete_tenant_role);
                route.put("/settings/roles/members/{id}", update_member_roles);
            }
        });
}

pub async fn permissions(user: &User, scope: Scope) -> laravel::Result<Vec<String>> {
    if !user.active {
        return Ok(Vec::new());
    }
    if let Some(organization_id) = scope.organization_id() {
        let membership = db::table("organization_memberships")
            .join(
                "organizations",
                col("organizations.id").eq(col("organization_memberships.organization_id")),
            )
            .filter(
                col("organization_memberships.user_id").eq(user.id)
                    & col("organization_memberships.organization_id").eq(organization_id)
                    & col("organizations.suspended").eq(false),
            )
            .use_write_connection()
            .exists()
            .await?;
        if !membership {
            return Ok(Vec::new());
        }
        if scope.is_owner(user.id).await? {
            return Ok(vec![WILDCARD.to_owned()]);
        }
    }

    let id = user.id;
    let key = scope.key();
    db::query!("SELECT DISTINCT p.name AS permission FROM model_has_roles mr JOIN roles r ON r.id = mr.role_id JOIN role_has_permissions rp ON rp.role_id = r.id JOIN permissions p ON p.id = rp.permission_id WHERE mr.team_id = {key} AND mr.model_type = 'user' AND mr.model_id = {id} AND ((r.team_id IS NULL AND {key} = 0) OR r.team_id = {key}) UNION SELECT DISTINCT p.name AS permission FROM model_has_permissions mp JOIN permissions p ON p.id = mp.permission_id WHERE mp.team_id = {key} AND mp.model_type = 'user' AND mp.model_id = {id} ORDER BY permission")
        .select_as::<String>()
        .await
}

struct Permission<'a> {
    scope: Scope,
    name: &'a str,
}

struct SitePolicy;

#[policy]
impl SitePolicy {
    async fn perform(user: &User, permission: &Permission<'_>) -> laravel::Result<Access> {
        if allows(user, permission.scope, permission.name).await? {
            Ok(Access::allow())
        } else {
            Ok(Access::deny("This action is not allowed."))
        }
    }
}

pub async fn require(user: &User, scope: Scope, permission: &str) -> laravel::Result<()> {
    user.authorize(
        SitePolicy::perform,
        &Permission {
            scope,
            name: permission,
        },
    )
    .await
}

pub async fn allows(user: &User, scope: Scope, permission: &str) -> laravel::Result<bool> {
    if scope.organization_id().is_some() && is_platform_permission(permission) {
        return Ok(false);
    }
    Ok(permissions(user, scope)
        .await?
        .iter()
        .any(|granted| granted == WILDCARD || granted == permission))
}

pub async fn remove_assignments(scope_key: i64, user_id: i64) -> laravel::Result<()> {
    db::query!(
        "DELETE FROM model_has_roles WHERE team_id = {scope_key} AND model_id = {user_id} AND model_type = 'user'"
    )
    .delete()
    .await?;
    db::query!(
        "DELETE FROM model_has_permissions WHERE team_id = {scope_key} AND model_id = {user_id} AND model_type = 'user'"
    )
    .delete()
    .await?;
    Ok(())
}

pub async fn bootstrap(name: &str, email: &str, password: Password) -> laravel::Result<()> {
    db::transaction(async |_tx| {
        // A unique index treats NULL team ids as distinct, so an upsert cannot detect a
        // repeated global role. Check it explicitly before inserting.
        let configured = db::table("roles")
            .filter(col("team_id").is_null() & col("name").eq(PLATFORM_ADMIN) & col("guard_name").eq("web"))
            .exists()
            .await?;
        if configured {
            return Err(std::io::Error::other("The initial administrator has already been configured.").into());
        }
        if User::query().filter(User::email.eq(email)).exists().await? {
            return Err(std::io::Error::other("The administrator email already exists.").into());
        }
        let user = create!(User {
            name,
            email,
            password,
            email_verified_at: laravel::now()
        })
        .await?;
        let user_id = user.id;
        let role_id = db::table("roles")
            .insert_get_id(
                db::values! {
                    team_id: Option::<i64>::None,
                    name: PLATFORM_ADMIN,
                    guard_name: "web",
                    created_at: laravel::now(),
                    updated_at: laravel::now(),
                },
                "id",
            )
            .await?;
        db::table("permissions")
            .insert_or_ignore(db::values! {
                name: WILDCARD,
                guard_name: "web",
                created_at: laravel::now(),
                updated_at: laravel::now(),
            })
            .await?;
        let permission_id = db::query!("SELECT id FROM permissions WHERE name = {WILDCARD} AND guard_name = 'web'")
            .scalar::<i64>()
            .await?
            .ok_or_else(|| std::io::Error::other("The wildcard permission was not returned."))?;
        db::table("role_has_permissions")
            .insert_or_ignore(db::values! { role_id: role_id, permission_id: permission_id })
            .await?;
        db::table("model_has_roles")
            .insert_or_ignore(db::values! { team_id: 0_i64, role_id: role_id, model_id: user_id, model_type: "user" })
            .await?;
        Ok(())
    })
    .await
}

#[derive(db::FromRow, Serialize)]
struct Role {
    id: i64,
    name: String,
}

#[derive(db::FromRow, Serialize)]
struct PublicUser {
    id: i64,
    name: String,
    email: String,
    active: bool,
}

#[derive(db::FromRow)]
struct Assignment {
    user_id: i64,
    role_id: i64,
}

#[derive(db::FromRow)]
struct Grant {
    role_id: i64,
    permission: String,
}

#[derive(Serialize)]
struct RoleView {
    id: i64,
    name: String,
    permissions: Vec<String>,
    protected: bool,
}

fn is_platform_permission(permission: &str) -> bool {
    permission.starts_with("platform.") || permission.starts_with("users.")
}

fn reserved_role(name: &str) -> bool {
    name.eq_ignore_ascii_case(PLATFORM_ADMIN)
}

async fn protected_user(user_id: i64) -> laravel::Result<bool> {
    let count = db::query!("SELECT COUNT(*) FROM model_has_roles mr JOIN roles r ON r.id = mr.role_id JOIN role_has_permissions rp ON rp.role_id = r.id JOIN permissions p ON p.id = rp.permission_id WHERE mr.team_id = 0 AND mr.model_type = 'user' AND mr.model_id = {user_id} AND r.team_id IS NULL AND p.name = {WILDCARD}").scalar::<i64>().await?;
    Ok(count.unwrap_or(0) > 0)
}

async fn role_views(scope: Scope) -> laravel::Result<Vec<RoleView>> {
    let key = scope.key();
    let records = db::query!(
        "SELECT id, name FROM roles WHERE ((team_id IS NULL AND {key} = 0) OR team_id = {key}) ORDER BY name"
    )
    .select_as::<Role>()
    .await?;
    let grants = db::query!("SELECT rp.role_id, p.name AS permission FROM role_has_permissions rp JOIN permissions p ON p.id = rp.permission_id JOIN roles r ON r.id = rp.role_id WHERE ((r.team_id IS NULL AND {key} = 0) OR r.team_id = {key}) ORDER BY p.name").select_as::<Grant>().await?;
    let mut grouped = BTreeMap::<i64, Vec<String>>::new();
    for grant in grants {
        grouped.entry(grant.role_id).or_default().push(grant.permission);
    }

    Ok(records
        .into_iter()
        .map(|role| RoleView {
            id: role.id,
            protected: reserved_role(&role.name),
            name: role.name,
            permissions: grouped.remove(&role.id).unwrap_or_default(),
        })
        .collect())
}

async fn validate_permissions(actor: &User, scope: Scope, proposed: &[String]) -> laravel::Result<BTreeSet<String>> {
    if proposed.len() > 100 {
        return Err(InvalidInput::new()
            .with("permissions", "Select no more than 100 permissions.")
            .into());
    }
    let grants = permissions(actor, scope).await?;
    let mut clean = BTreeSet::new();
    for value in proposed {
        let permission = value.trim();
        let valid = permission.len() <= 96
            && permission.contains('.')
            && permission.split('.').all(|part| !part.is_empty())
            && permission
                .bytes()
                .all(|byte| byte.is_ascii_lowercase() || byte.is_ascii_digit() || matches!(byte, b'_' | b'.' | b'-'));
        if !valid || (scope.organization_id().is_some() && is_platform_permission(permission)) {
            return Err(InvalidInput::new()
                .with("permissions", "Use allowed permissions in resource.action format.")
                .into());
        }
        if !grants.iter().any(|grant| grant == WILDCARD || grant == permission) {
            return Err(laravel::abort(403));
        }
        clean.insert(permission.to_owned());
    }
    Ok(clean)
}

#[laravel::input]
#[validate(authenticated)]
pub struct RoleInput {
    #[validate(required, max_length(80))]
    name: String,
    #[serde(default)]
    permissions: Vec<String>,
}

async fn role_edit(actor: &User, scope: Scope, id: Option<i64>, form: RoleInput) -> laravel::Result<Redirect> {
    require(actor, scope, "roles.manage").await?;
    if reserved_role(&form.name) {
        return Err(InvalidInput::new()
            .with("name", "This name is reserved for the platform administrator.")
            .into());
    }

    let key = scope.key();
    let grants = validate_permissions(actor, scope, &form.permissions).await?;
    db::transaction(async |tx| {
        let current = db::query!("SELECT id, name FROM roles WHERE ((team_id IS NULL AND {key} = 0) OR team_id = {key}) AND name = {form.name}")
            .select_one_as::<Role>()
            .await?;
        if current.as_ref().is_some_and(|role| Some(role.id) != id) {
            return Err(InvalidInput::new()
                .with("name", "A role with that name already exists.")
                .into());
        }

        let role_id = if let Some(role_id) = id {
            let target = scoped_role(scope, role_id).await?;
            laravel::abort_if(reserved_role(&target.name), 403)?;
            check_role_grant(actor, scope, role_id).await?;
            db::query!("UPDATE roles SET name = {form.name}, updated_at = CURRENT_TIMESTAMP WHERE id = {role_id} AND ((team_id IS NULL AND {key} = 0) OR team_id = {key})")
                .update()
                .await?;
            db::query!("DELETE FROM role_has_permissions WHERE role_id = {role_id}")
                .delete()
                .await?;
            role_id
        } else {
            let team_id = if key == 0 { None } else { Some(key) };
            db::table("roles")
                .insert_get_id(
                    db::values! {
                        team_id: team_id,
                        name: form.name.as_str(),
                        guard_name: "web",
                        created_at: laravel::now(),
                        updated_at: laravel::now(),
                    },
                    "id",
                )
                .await?
        };

        for permission in &grants {
            db::table("permissions")
                .insert_or_ignore(db::values! {
                    name: permission.as_str(),
                    guard_name: "web",
                    created_at: laravel::now(),
                    updated_at: laravel::now(),
                })
                .await?;
            let permission_id = db::query!("SELECT id FROM permissions WHERE name = {permission} AND guard_name = 'web'").scalar::<i64>().await?
                .ok_or_else(|| std::io::Error::other("A permission ID was not returned."))?;
            db::table("role_has_permissions")
                .insert_or_ignore(db::values! { role_id: role_id, permission_id: permission_id })
                .await?;
        }
        let action = if id.is_some() { "role.updated" } else { "role.created" };
        write_audit(
            tx,
            actor,
            scope,
            action,
            "role",
            role_id,
            serde_json::json!({"name": form.name, "permissions": grants}),
        )
        .await?;
        Ok(())
    })
    .await?;

    Ok(Redirect::back().with("status", "Role saved."))
}

async fn scoped_role(scope: Scope, role_id: i64) -> laravel::Result<Role> {
    let key = scope.key();
    db::query!(
        "SELECT id, name FROM roles WHERE id = {role_id} AND ((team_id IS NULL AND {key} = 0) OR team_id = {key})"
    )
    .select_one_as()
    .await?
    .ok_or_else(|| laravel::abort(404))
}

async fn check_role_grant(actor: &User, scope: Scope, role_id: i64) -> laravel::Result<()> {
    let proposed = db::query!("SELECT p.name AS permission FROM role_has_permissions rp JOIN permissions p ON p.id = rp.permission_id WHERE rp.role_id = {role_id}")
        .select_as::<String>()
        .await?;
    laravel::abort_if(proposed.iter().any(|permission| permission == WILDCARD), 403)?;
    validate_permissions(actor, scope, &proposed).await?;
    Ok(())
}

async fn role_delete(actor: &User, scope: Scope, role_id: i64) -> laravel::Result<Redirect> {
    require(actor, scope, "roles.manage").await?;
    let key = scope.key();
    db::transaction(async |tx| {
        let role = scoped_role(scope, role_id).await?;
        laravel::abort_if(reserved_role(&role.name), 403)?;
        check_role_grant(actor, scope, role_id).await?;
        db::query!("DELETE FROM roles WHERE id = {role_id} AND ((team_id IS NULL AND {key} = 0) OR team_id = {key})")
            .delete()
            .await?;
        write_audit(
            tx,
            actor,
            scope,
            "role.deleted",
            "role",
            role_id,
            serde_json::json!({ "name": role.name }),
        )
        .await?;
        Ok(())
    })
    .await?;

    Ok(Redirect::back().with("status", "Role deleted."))
}

async fn global_roles(user: Authenticated<User>) -> laravel::Result<Page> {
    roles_page(&user, Scope::global(), "/admin/roles").await
}

async fn create_global_role(user: Authenticated<User>, Valid(form): Valid<RoleInput>) -> laravel::Result<Redirect> {
    role_edit(&user, Scope::global(), None, form).await
}

async fn update_global_role(
    user: Authenticated<User>,
    Params(id): Params<i64>,
    Valid(form): Valid<RoleInput>,
) -> laravel::Result<Redirect> {
    role_edit(&user, Scope::global(), Some(id), form).await
}

async fn delete_global_role(user: Authenticated<User>, Params(id): Params<i64>) -> laravel::Result<Redirect> {
    role_delete(&user, Scope::global(), id).await
}

#[cfg(feature = "tenancy")]
async fn tenant_roles(user: Authenticated<User>, session: Session) -> laravel::Result<Page> {
    roles_page(&user, tenancy::authorize(&user, &session).await?, "/settings/roles").await
}

#[cfg(feature = "tenancy")]
async fn create_tenant_role(
    user: Authenticated<User>,
    session: Session,
    Valid(form): Valid<RoleInput>,
) -> laravel::Result<Redirect> {
    role_edit(&user, tenancy::authorize(&user, &session).await?, None, form).await
}

#[cfg(feature = "tenancy")]
async fn update_tenant_role(
    user: Authenticated<User>,
    session: Session,
    Params(id): Params<i64>,
    Valid(form): Valid<RoleInput>,
) -> laravel::Result<Redirect> {
    role_edit(&user, tenancy::authorize(&user, &session).await?, Some(id), form).await
}

#[cfg(feature = "tenancy")]
async fn delete_tenant_role(
    user: Authenticated<User>,
    session: Session,
    Params(id): Params<i64>,
) -> laravel::Result<Redirect> {
    role_delete(&user, tenancy::authorize(&user, &session).await?, id).await
}

async fn roles_page(user: &User, scope: Scope, endpoint: &str) -> laravel::Result<Page> {
    require(user, scope, "roles.manage").await?;
    let roles = role_views(scope).await?;
    let mut members = Vec::<PublicUser>::new();

    if let Some(organization_id) = scope.organization_id() {
        members = db::query!("SELECT u.id, u.name, u.email, u.active FROM organization_memberships m JOIN users u ON m.user_id = u.id WHERE m.organization_id = {organization_id} ORDER BY u.name, u.id").select_as().await?;
    }
    let assigned = assignments(scope).await?;

    Ok(inertia::render(
        "Starter/Roles",
        props! { roles, endpoint, members, assigned },
    ))
}

#[laravel::query]
pub struct UsersQuery {
    #[default]
    search: String,
    #[default]
    status: String,
    #[default]
    page: u32,
    #[default]
    sort: String,
}

async fn users(user: Authenticated<User>, Query(query): Query<UsersQuery>) -> laravel::Result<Page> {
    let scope = Scope::global();
    let manage_users = allows(&user, scope, "users.manage").await?;
    if !manage_users {
        require(&user, scope, "users.read").await?;
    }
    let search: String = query.search.trim().chars().take(96).collect();
    let status = match query.status.as_str() {
        "active" => "active",
        "inactive" => "inactive",
        _ => "",
    };
    let mut builder = db::table("users").select(["id", "name", "email", "active"]);

    if !search.is_empty() {
        let pattern = format!("%{}%", search.to_lowercase());
        builder = builder.filter(db::raw!("LOWER(name) LIKE {pattern} OR LOWER(email) LIKE {pattern}"));
    }
    if !status.is_empty() {
        builder = builder.filter(col("active").eq(status == "active"));
    }
    let total = builder.count().await?;
    let page = u64::from(query.page).clamp(1, total.div_ceil(25).max(1));
    let (sort, order) = match query.sort.as_str() {
        "email" => ("email", col("email").asc()),
        "id_desc" => ("id_desc", col("id").desc()),
        _ => ("name", col("name").asc()),
    };
    let rows = builder
        .order_by(order)
        .order_by("id")
        .for_page(page, 25)
        .get::<PublicUser>()
        .await?;
    let manage_roles = allows(&user, scope, "roles.manage").await?;
    let roles = if manage_roles {
        role_views(scope).await?
    } else {
        Vec::new()
    };
    let ids = rows.iter().map(|row| row.id).collect::<Vec<_>>();
    let assigned = if manage_roles {
        assignments_for_users(scope, &ids).await?
    } else {
        BTreeMap::new()
    };
    let protected = if let Some(admin) = roles.iter().find(|role| role.protected) {
        assigned
            .iter()
            .filter_map(|(user_id, roles)| roles.contains(&admin.id).then_some(*user_id))
            .collect::<Vec<_>>()
    } else {
        Vec::new()
    };

    Ok(inertia::render(
        "Starter/Users",
        props! {
            users => rows, roles, assigned, protected, page, total, search, statusFilter => status, sort, actorId => user.id, manageRoles => manage_roles, manageUsers => manage_users
        },
    ))
}

async fn assignments(scope: Scope) -> laravel::Result<BTreeMap<i64, Vec<i64>>> {
    let key = scope.key();
    let rows = db::query!("SELECT model_id AS user_id, role_id FROM model_has_roles WHERE team_id = {key} AND model_type = 'user' ORDER BY model_id, role_id")
        .select_as::<Assignment>()
        .await?;
    Ok(assignments_map(rows))
}

async fn assignments_for_users(scope: Scope, user_ids: &[i64]) -> laravel::Result<BTreeMap<i64, Vec<i64>>> {
    let key = scope.key();
    let rows = db::query!("SELECT model_id AS user_id, role_id FROM model_has_roles WHERE team_id = {key} AND model_type = 'user' ORDER BY model_id, role_id")
        .select_as::<Assignment>()
        .await?;
    Ok(assignments_map(
        rows.into_iter().filter(|row| user_ids.contains(&row.user_id)).collect(),
    ))
}

fn assignments_map(rows: Vec<Assignment>) -> BTreeMap<i64, Vec<i64>> {
    let mut mapped = BTreeMap::<i64, Vec<i64>>::new();
    for row in rows {
        mapped.entry(row.user_id).or_default().push(row.role_id);
    }
    mapped
}

#[laravel::input]
#[validate(authenticated)]
pub struct CreateUser {
    #[validate(required, max_length(120))]
    name: String,
    #[transform(lowercase)]
    #[validate(required, max_length(254), email, unique(User::email))]
    email: String,
}

async fn create_user(
    actor: Authenticated<User>,
    passwords: Passwords<User>,
    request: Request,
) -> laravel::Result<Redirect> {
    let scope = Scope::global();
    require(&actor, scope, "users.manage").await?;
    let form = request.validate::<CreateUser>().await?;
    let password = laravel::str::random(48);
    db::transaction(async |tx| {
        let user = create!(User {
            name: &form.name,
            email: &form.email,
            password: password.as_str()
        })
        .await?;
        passwords.send_reset_link(&user.email).await?;
        write_audit(
            tx,
            &actor,
            scope,
            "user.created",
            "user",
            user.id,
            serde_json::json!({"active": true}),
        )
        .await?;
        Ok(())
    })
    .await?;

    Ok(Redirect::back().with("status", "User created and invited to set their password."))
}

#[laravel::input]
#[validate(authenticated)]
pub struct EditUser {
    #[validate(required, max_length(120))]
    name: String,
    active: bool,
}

async fn update_user(
    actor: Authenticated<User>,
    Params(id): Params<i64>,
    request: Request,
) -> laravel::Result<Redirect> {
    let scope = Scope::global();
    require(&actor, scope, "users.manage").await?;
    laravel::abort_if(id == actor.id || protected_user(id).await?, 403)?;
    let form = request.validate::<EditUser>().await?;
    let mut user = User::find_or_fail(id).await?;
    let changed = user.active != form.active;
    let remembered = if changed && !form.active {
        None
    } else {
        user.remember_token.clone()
    };

    db::transaction(async |tx| {
        update!(user {
            name: &form.name,
            active: form.active,
            remember_token: remembered
        })
        .await?;
        if changed && !form.active {
            db::query!("DELETE FROM sessions WHERE user_id = {id}").delete().await?;
        }
        write_audit(
            tx,
            &actor,
            scope,
            "user.updated",
            "user",
            id,
            serde_json::json!({"active": form.active}),
        )
        .await?;
        Ok(())
    })
    .await?;

    Ok(Redirect::back().with("status", "User updated."))
}

#[laravel::input]
#[validate(authenticated)]
pub struct AssignRoles {
    #[serde(default)]
    role_ids: Vec<i64>,
}

async fn assign_roles(actor: &User, scope: Scope, target: i64, input: AssignRoles) -> laravel::Result<Redirect> {
    require(actor, scope, "roles.manage").await?;
    laravel::abort_if(actor.id == target, 403)?;
    let key = scope.key();

    if let Some(organization_id) = scope.organization_id() {
        let exists = db::table("organization_memberships")
            .filter(col("organization_id").eq(organization_id) & col("user_id").eq(target))
            .exists()
            .await?;
        laravel::abort_unless(exists, 404)?;
        laravel::abort_if(scope.is_owner(target).await?, 403)?;
    } else {
        User::find_or_fail(target).await?;
        laravel::abort_if(protected_user(target).await?, 403)?;
    }

    if input.role_ids.len() > 40 {
        return Err(InvalidInput::new()
            .with("role_ids", "Select no more than 40 roles.")
            .into());
    }
    let proposed: BTreeSet<_> = input.role_ids.into_iter().collect();

    db::transaction(async |tx| {
        let existing = db::query!("SELECT role_id FROM model_has_roles WHERE team_id = {key} AND model_id = {target} AND model_type = 'user'")
            .select_as::<i64>().await?.into_iter().collect::<BTreeSet<_>>();

        for role_id in existing.symmetric_difference(&proposed) {
            scoped_role(scope, *role_id).await?;
            check_role_grant(actor, scope, *role_id).await?;
        }
        for role_id in existing.difference(&proposed) {
            db::query!("DELETE FROM model_has_roles WHERE team_id = {key} AND model_id = {target} AND role_id = {role_id} AND model_type = 'user'").delete().await?;
        }
        for role_id in proposed.difference(&existing) {
            db::table("model_has_roles")
                .insert_or_ignore(db::values! { team_id: key, role_id: *role_id, model_id: target, model_type: "user" })
                .await?;
        }
        write_audit(tx, actor, scope, "user.roles_updated", "user", target, serde_json::json!({"roles": proposed})).await?;
        Ok(())
    }).await?;

    Ok(Redirect::back().with("status", "Roles updated."))
}

async fn update_user_roles(
    actor: Authenticated<User>,
    Params(id): Params<i64>,
    Valid(form): Valid<AssignRoles>,
) -> laravel::Result<Redirect> {
    assign_roles(&actor, Scope::global(), id, form).await
}

#[cfg(feature = "tenancy")]
async fn update_member_roles(
    actor: Authenticated<User>,
    session: Session,
    Params(id): Params<i64>,
    Valid(form): Valid<AssignRoles>,
) -> laravel::Result<Redirect> {
    assign_roles(&actor, tenancy::authorize(&actor, &session).await?, id, form).await
}

async fn write_audit(
    tx: &mut AnyTransaction<'_>,
    actor: &User,
    scope: Scope,
    action: &str,
    resource: &str,
    resource_id: i64,
    changes: serde_json::Value,
) -> laravel::Result<()> {
    audit::record(tx, scope, actor.id, action, resource, &resource_id.to_string(), changes).await
}
