//! Application modules owned by the starter and generated application.

pub mod access;
pub mod account;
pub mod audit;
pub mod documents;
#[cfg(feature = "enterprise")]
pub mod enterprise;
pub mod external_api;
pub mod generated;
pub mod generators;
pub mod notifications;
pub mod preferences;
pub mod resources;
pub mod tenancy;
#[cfg(debug_assertions)]
pub(crate) mod test_mail;

#[cfg(feature = "customers")]
pub mod customers;

use laravel::auth::Authenticate;
use laravel::inertia::{self, Page, props};
use laravel::prelude::*;
use serde_json::{Value, json};

use crate::models::User;

pub fn routes(route: &mut Router) {
    account::routes(route);
    route
        .middleware((Authenticate, account::require_verified))
        .group(|route| {
            route.get("/dashboard", dashboard);
            route.get("/components", async || inertia::render("Starter/Components", props! {}));
            #[cfg(feature = "studio-examples")]
            route.get("/studio", studio);
            access::routes(route);
            tenancy::routes(route);
            audit::routes(route);
            notifications::routes(route);
            documents::routes(route);
            preferences::routes(route);
            external_api::web_routes(route);
            generated::routes(route);
            #[cfg(feature = "enterprise")]
            enterprise::routes(route);
            #[cfg(feature = "customers")]
            customers::routes(route);
        });
}

#[laravel::auth::page(home)]
pub async fn dashboard(user: Authenticated<User>, request: Request) -> laravel::Result<Page> {
    let choices = tenancy::shared(&user, request.session()?).await?;
    let scope = tenancy::active(&user, request.session()?).await?;
    let mut metrics = Vec::new();
    let mut activity: Vec<Value> = Vec::new();
    if tenancy::enabled() {
        metrics.push(json!({"label": "Organizations", "value": choices.organizations.len(), "href": "/organizations"}));
    }
    if let Some(scope) = scope {
        let can = access::permissions(&user, scope).await?;
        if can.iter().any(|p| p == "*" || p == "audit.read") {
            let query = scope.query("audit_events");
            metrics.push(json!({"label": "Audit events", "value": query.count().await?, "href": "/audit"}));
            activity = query
                .select(["action", "resource", "occurred_at"])
                .order_by(laravel::db::col("id").desc())
                .limit(6)
                .get::<(String, String, laravel::time::Timestamp)>()
                .await?
                .into_iter()
                .map(|(action, resource, date)| json!({"action": action, "resource": resource, "created_at": date}))
                .collect();
        }
        if can.iter().any(|p| p == "*" || p == "documents.read") {
            let total = scope.query("starter_documents").count().await?;
            metrics.push(json!({"label": "Documents", "value": total, "href": "/documents"}));
        }
        #[cfg(feature = "customers")]
        if can.iter().any(|p| p == "*" || p == "customers.read") {
            let query = scope.query("customers");
            metrics.push(json!({"label": "Customers", "value": query.count().await?, "href": "/customers"}));
            let active = query.filter(laravel::db::col("status").eq("active")).count().await?;
            metrics
                .push(json!({"label": "Active customers", "value": active, "href": "/customers?filter_status=active"}));
        }
    }
    Ok(inertia::render(
        "Starter/Dashboard",
        props! {
            metrics => metrics,
            activity => activity,
            requires_organization => tenancy::enabled() && scope.is_none(),
        },
    ))
}

#[cfg(feature = "studio-examples")]
#[laravel::query]
struct GalleryQuery {
    screen: Option<String>,
}

#[cfg(feature = "studio-examples")]
async fn studio(request: Request) -> laravel::Result<Page> {
    let query: GalleryQuery = request.query().await?;
    let screen = query.screen.filter(|id| {
        id.len() <= 50
            && id
                .bytes()
                .all(|b| b.is_ascii_lowercase() || b.is_ascii_digit() || b == b'-')
    });
    Ok(inertia::render("Starter/Studio", props! { screen => screen }))
}

pub(super) fn sha256_hex(bytes: &[u8]) -> String {
    use sha2::{Digest, Sha256};
    use std::fmt::Write as _;
    let mut output = String::with_capacity(64);
    for byte in Sha256::digest(bytes) {
        write!(output, "{byte:02x}").expect("write to string");
    }
    output
}
