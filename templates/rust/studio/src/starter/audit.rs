//! Transactional activity records and authorized, scope-bound browsing.

use laravel::auth::{Authenticate, Authenticated};
use laravel::db::{self, AnyTransaction, Builder, col};
use laravel::inertia::{self, Page, props};
use laravel::prelude::*;
use laravel::time::Timestamp;
use serde::Serialize;
use serde_json::Value;

use crate::models::User;

use super::{
    access,
    tenancy::{self, Scope},
};

pub fn routes(route: &mut Router) {
    route.get("/audit", index).middleware(Authenticate);
    route.get("/audit/export", export).middleware(Authenticate);
}

#[derive(Debug, Clone, Copy)]
pub enum Outcome {
    Applied,
    Denied,
    Failed,
}

impl Outcome {
    const fn code(self) -> &'static str {
        match self {
            Self::Applied => "applied",
            Self::Denied => "denied",
            Self::Failed => "failed",
        }
    }
}

pub async fn record(
    tx: &mut AnyTransaction<'_>,
    scope: Scope,
    actor_id: i64,
    action: &str,
    resource: &str,
    resource_id: &str,
    changes: Value,
) -> laravel::Result<()> {
    record_outcome(
        tx,
        scope,
        actor_id,
        action,
        resource,
        resource_id,
        Outcome::Applied,
        changes,
    )
    .await
}

/// Supply safe changed fields only. Secret and private field names are stripped recursively as defense in depth.
#[allow(clippy::too_many_arguments)]
pub async fn record_outcome(
    tx: &mut AnyTransaction<'_>,
    scope: Scope,
    actor_id: i64,
    action: &str,
    resource: &str,
    resource_id: &str,
    outcome: Outcome,
    mut changes: Value,
) -> laravel::Result<()> {
    let scope_id = scope.key();
    let correlation_id = laravel::context::get::<String>("request_id")
        .filter(|id| id.len() <= 36 && id.bytes().all(|b| b.is_ascii_alphanumeric() || b == b'-'))
        .unwrap_or_else(|| {
            let id = laravel::str::uuid().to_string();
            laravel::context::add("request_id", id.clone());
            id
        });
    let outcome = outcome.code();
    redact(&mut changes, 0);
    let changes = changes.to_string();
    let changes = if changes.len() <= 8192 {
        changes
    } else {
        r#"{"truncated":true}"#.to_owned()
    };

    db::query!(
        tx,
        "INSERT INTO audit_events \
        (scope_id, actor_id, action, resource, resource_id, correlation_id, outcome, changes) \
        VALUES ({scope_id}, {actor_id}, {action}, {resource}, {resource_id}, {correlation_id}, {outcome}, {changes})"
    )
    .insert()
    .await?;
    Ok(())
}

fn redact(value: &mut Value, depth: usize) {
    if depth >= 6 {
        *value = Value::Null;
        return;
    }

    match value {
        Value::Object(fields) => {
            fields.retain(|key, _| {
                let normalized: String = key
                    .chars()
                    .filter(char::is_ascii_alphanumeric)
                    .flat_map(char::to_lowercase)
                    .collect();
                ![
                    "password",
                    "token",
                    "secret",
                    "cookie",
                    "signature",
                    "authorization",
                    "email",
                    "phone",
                    "address",
                    "payload",
                    "credential",
                    "privatekey",
                    "apikey",
                    "refreshtoken",
                ]
                .iter()
                .any(|sensitive| normalized.contains(sensitive))
            });
            for value in fields.values_mut() {
                redact(value, depth + 1);
            }
        }
        Value::Array(items) => {
            items.truncate(30);
            for item in items {
                redact(item, depth + 1);
            }
        }
        Value::String(value) if value.chars().count() > 240 => {
            *value = value.chars().take(240).collect();
        }
        _ => {}
    }
}

#[derive(db::FromRow, Serialize)]
struct Entry {
    id: i64,
    scope_id: i64,
    actor_id: i64,
    action: String,
    resource: String,
    resource_id: String,
    correlation_id: String,
    outcome: String,
    changes: String,
    occurred_at: Timestamp,
}

#[laravel::query]
#[derive(Serialize)]
struct Filters {
    q: Option<String>,
    action: Option<String>,
    resource: Option<String>,
    actor: Option<i64>,
    outcome: Option<String>,
    page: Option<u64>,
}

fn filtered(scope: Scope, filters: &Filters) -> Builder {
    let mut query = scope.query("audit_events");
    if let Some(search) = filters.q.as_deref().filter(|value| !value.trim().is_empty()) {
        let search: String = search.trim().chars().take(100).collect();
        query = query.filter(
            col("action").contains(&search)
                | col("resource").contains(&search)
                | col("resource_id").contains(&search)
                | col("correlation_id").contains(&search),
        );
    }
    if let Some(action) = filters.action.as_deref().filter(|s| !s.is_empty() && s.len() <= 64) {
        query = query.filter(col("action").eq(action));
    }
    if let Some(resource) = filters.resource.as_deref().filter(|s| !s.is_empty() && s.len() <= 64) {
        query = query.filter(col("resource").eq(resource));
    }
    if let Some(actor) = filters.actor {
        query = query.filter(col("actor_id").eq(actor));
    }
    if let Some(outcome) = filters
        .outcome
        .as_deref()
        .filter(|s| matches!(*s, "applied" | "denied" | "failed"))
    {
        query = query.filter(col("outcome").eq(outcome));
    }
    query
}

async fn index(
    Authenticated(user): Authenticated<User>,
    session: Session,
    Query(filters): Query<Filters>,
) -> laravel::Result<Page> {
    let scope = tenancy::authorize(&user, &session).await?;
    access::require(&user, scope, "audit.read").await?;
    let can_export = access::allows(&user, scope, "audit.export").await?;
    let query = filtered(scope, &filters);
    let total = query.count().await?;
    let per_page = 25_u64;
    let page = filters.page.unwrap_or(1).clamp(1, total.div_ceil(per_page).max(1));
    let entries = query
        .order_by(col("id").desc())
        .offset((page - 1) * per_page)
        .limit(per_page)
        .get::<Entry>()
        .await?;

    Ok(inertia::render(
        "Starter/Audit",
        props! { entries, filters, total, page, per_page, can_export },
    ))
}

async fn export(
    Authenticated(user): Authenticated<User>,
    session: Session,
    Query(filters): Query<Filters>,
) -> laravel::Result<Response> {
    let scope = tenancy::authorize(&user, &session).await?;
    access::require(&user, scope, "audit.export").await?;
    let entries = filtered(scope, &filters)
        .order_by(col("id").desc())
        .limit(5001)
        .get::<Entry>()
        .await?;
    if entries.len() > 5000 {
        return Err(laravel::abort_with(
            422,
            "Filter the audit log to at most 5,000 events before exporting.",
        ));
    }

    let mut csv = String::from(
        "id,organization_id,actor_id,action,resource,resource_id,correlation_id,outcome,occurred_at,changes\r\n",
    );
    for entry in entries {
        csv.push_str(
            &[
                entry.id.to_string(),
                if entry.scope_id > 0 {
                    entry.scope_id.to_string()
                } else {
                    String::new()
                },
                entry.actor_id.to_string(),
                csv_cell(&entry.action),
                csv_cell(&entry.resource),
                csv_cell(&entry.resource_id),
                csv_cell(&entry.correlation_id),
                csv_cell(&entry.outcome),
                csv_cell(&entry.occurred_at.to_string()),
                csv_cell(&entry.changes),
            ]
            .join(","),
        );
        csv.push_str("\r\n");
    }

    Ok(csv
        .with_header("content-type", "text/csv; charset=utf-8")
        .with_header("content-disposition", "attachment; filename=\"audit.csv\"")
        .with_header("cache-control", "no-store"))
}

fn csv_cell(value: &str) -> String {
    let decoded = value.trim_start_matches(|c: char| c.is_ascii_whitespace() || c.is_ascii_control());
    let prefix = if matches!(decoded.chars().next(), Some('=' | '+' | '-' | '@'))
        || matches!(value.chars().next(), Some('\t' | '\r' | '\n'))
    {
        "'"
    } else {
        ""
    };
    format!("\"{prefix}{}\"", value.replace('"', "\"\""))
}

#[cfg(test)]
mod tests {
    use super::*;
    use serde_json::json;

    #[test]
    fn nested_audit_values_omit_secrets() {
        let mut changes = json!({
            "name": "Example",
            "nested": {"apiKey": "secret", "old_email": "private", "status": "active"},
            "list": [{"password_digest": "private", "flag": true}]
        });
        redact(&mut changes, 0);
        assert_eq!(
            changes,
            json!({"name":"Example","nested":{"status":"active"},"list":[{"flag":true}]})
        );
    }

    #[test]
    fn escapes_formula_prefixes_and_quoting() {
        assert_eq!(csv_cell(" =1+1"), "\"' =1+1\"");
        assert_eq!(csv_cell("\ttext"), "\"'\ttext\"");
        assert_eq!(csv_cell("a\"b"), "\"a\"\"b\"");
    }
}
