use laravel::inertia::{self, Props, props};
use laravel::prelude::*;
use serde_json::{Value, json};

use crate::models::User;
use crate::starter::{access, generated, notifications, preferences, tenancy};

pub struct HandleInertiaRequests;

impl inertia::Middleware for HandleInertiaRequests {
    async fn share(&self, request: &Request) -> laravel::Result<Props> {
        let status = request
            .session()
            .ok()
            .and_then(|session| session.get::<String>("status"));
        let shell = if matches!(request.method().as_str(), "GET" | "HEAD") {
            match request.user::<User>().await?.filter(|user| user.active) {
                Some(user) => share_shell(&user, request.session()?).await?,
                None => Value::Null,
            }
        } else {
            Value::Null
        };
        Ok(props! {
            name => laravel::config().app.name.clone(),
            status => status,
            _starter => shell,
        })
    }

    fn error_page(&self) -> Option<&str> {
        Some("Error")
    }

    fn configure(&self, config: inertia::Config) -> inertia::Config {
        config.encrypt_history(true)
    }
}

async fn share_shell(user: &User, session: &Session) -> laravel::Result<Value> {
    let organizations = tenancy::shared(user, session).await?;
    let scope = tenancy::active(user, session).await?;
    let permissions = if let Some(scope) = scope {
        access::permissions(user, scope).await?
    } else {
        Vec::new()
    };
    let global = if scope == Some(tenancy::Scope::global()) {
        permissions.clone()
    } else {
        access::permissions(user, tenancy::Scope::global()).await?
    };
    let has = |key: &str| {
        permissions
            .iter()
            .any(|permission| permission == "*" || permission == key)
    };
    let has_global = |key: &str| global.iter().any(|permission| permission == "*" || permission == key);
    let mut navigation = vec![link("Dashboard", "/dashboard", "layout-dashboard")];
    if tenancy::enabled() {
        navigation.push(link("Organizations", "/organizations", "building-2"));
        if has_global("platform.organizations.manage") {
            navigation.push(link("Platform", "/platform/organizations", "globe"));
        }
    }
    if has_global("users.read") || has_global("users.manage") {
        navigation.push(link("Users", "/admin/users", "users"));
    }
    if has("roles.manage") {
        navigation.push(link(
            "Roles",
            if tenancy::enabled() {
                "/settings/roles"
            } else {
                "/admin/roles"
            },
            "shield",
        ));
    }
    #[cfg(feature = "customers")]
    if has("customers.read") {
        navigation.push(link("Customers", "/customers", "contact"));
    }
    for resource in generated::resources() {
        let visible = if resource.tenant_scoped {
            has(&resource.permission("read"))
        } else {
            has_global(&resource.permission("read"))
        };
        if visible {
            navigation.push(link(resource.label, resource.base_path, "table"));
        }
    }
    if has("documents.read") {
        navigation.push(link("Documents", "/documents", "files"));
    }
    if has("audit.read") {
        navigation.push(link("Audit log", "/audit", "history"));
    }
    #[cfg(feature = "enterprise")]
    if has("enterprise.read") {
        navigation.push(link("Enterprise", "/enterprise", "workflow"));
    }
    if has("api-tokens.manage") {
        navigation.push(link("API tokens", "/settings/api-tokens", "key-round"));
    }
    if scope.is_some() {
        navigation.push(link("Notifications", "/notifications", "bell"));
    }
    navigation.push(link("Account", "/settings/account", "user-round"));
    navigation.push(link("Appearance", "/settings/appearance", "palette"));
    navigation.push(link("Components", "/components", "panels-top-left"));
    if cfg!(feature = "studio-examples") {
        navigation.push(link("Studio gallery", "/studio", "gallery-horizontal"));
    }

    let unread = if let Some(scope) = scope {
        notifications::unread_count(user.id, scope).await?
    } else {
        0
    };
    Ok(json!({
        "user": { "id": user.id, "name": user.name, "email": user.email },
        "permissions": permissions,
        "tenant": organizations.tenant,
        "organizations": organizations.organizations,
        "navigation": navigation,
        "appearance": preferences::current(user.id).await?,
        "unread_notifications": unread,
    }))
}

fn link(label: &str, href: &str, icon: &str) -> Value {
    json!({ "label": label, "href": href, "icon": icon })
}
