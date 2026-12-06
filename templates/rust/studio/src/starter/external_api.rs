use laravel::auth::Authenticate;
use laravel::db::{self, AnyRow, Builder, FromRow, col, values};
use laravel::http::header;
use laravel::http::middleware::Throttle;
use laravel::inertia::{self, Page, props};
use laravel::prelude::*;
use laravel::time::Timestamp;
use serde::Serialize;
use serde_json::{Value, json};
#[cfg(feature = "enterprise")]
use sha2::Sha256;
use uuid::Uuid;

use crate::models::User;
use crate::starter::{
    access, audit, documents,
    tenancy::{self, Scope},
};

const TABLE: &str = "starter_api_tokens";
#[cfg(feature = "enterprise")]
pub(crate) const INBOX: &str = "starter_webhook_inbox";
const MANAGE: &str = "api-tokens.manage";

#[laravel::query]
struct PageQuery {
    page: Option<u64>,
}

#[derive(Serialize)]
struct TokenView {
    id: String,
    label: String,
    purpose: String,
    created_at: Timestamp,
    expires_at: Timestamp,
    revoked_at: Option<Timestamp>,
}

impl FromRow for TokenView {
    fn from_row(row: &AnyRow) -> laravel::Result<Self> {
        Ok(Self {
            id: row.try_get("id")?,
            label: row.try_get("label")?,
            purpose: row.try_get("purpose")?,
            created_at: row.try_get("created_at")?,
            expires_at: row.try_get("expires_at")?,
            revoked_at: row.try_get("revoked_at")?,
        })
    }
}

#[laravel::input]
#[validate(authenticated)]
struct NewToken {
    #[validate(required, max_length(100))]
    label: String,
    purpose: String,
}

pub fn web_routes(route: &mut Router) {
    route.middleware(Authenticate).group(|route| {
        route.get("/settings/api-tokens", index);
        route
            .post("/settings/api-tokens", issue)
            .middleware(Throttle::per_hour(20).bucket("starter.api.issue"));
        route.delete("/settings/api-tokens/{id}", revoke);
    });
}

pub fn routes(route: &mut Router) {
    route
        .get("/v1/documents", documents_index)
        .middleware(Throttle::per_minute(60).bucket("starter.api"));
    #[cfg(feature = "enterprise")]
    route
        .post("/v1/webhooks/{id}", receive)
        .middleware(Throttle::per_minute(120).bucket("starter.webhooks"));
}

fn own_tokens(scope: Scope, owner_id: i64) -> Builder {
    scope.query(TABLE).filter(col("owner_id").eq(owner_id))
}

async fn index(user: Authenticated<User>, session: Session) -> laravel::Result<Page> {
    let scope = tenancy::authorize(&user, &session).await?;
    access::require(&user, scope, MANAGE).await?;
    let tokens = own_tokens(scope, user.id)
        .latest("created_at")
        .limit(100)
        .get::<TokenView>()
        .await?;
    let webhooks_enabled = cfg!(feature = "enterprise") && access::allows(&user, scope, "enterprise.read").await?;
    Ok(inertia::render(
        "Starter/ApiTokens",
        props! { tokens, webhooks_enabled },
    ))
}

async fn issue(user: Authenticated<User>, session: Session, Valid(form): Valid<NewToken>) -> laravel::Result<Response> {
    let scope = tenancy::authorize(&user, &session).await?;
    access::require(&user, scope, MANAGE).await?;
    let is_webhook = form.purpose == "webhook";
    if is_webhook && cfg!(feature = "enterprise") {
        access::require(&user, scope, "enterprise.read").await?;
    } else if form.purpose == "documents.read" {
        access::require(&user, scope, "documents.read").await?;
    } else {
        return Err(laravel::abort_with(422, "Unknown credential purpose."));
    }

    let id = Uuid::new_v4().to_string();
    let secret = laravel::str::random(64);
    let token_hash = (!is_webhook).then(|| digest(secret.as_bytes()));
    let signing_key = is_webhook
        .then(|| laravel::crypt::encrypt_string(&secret))
        .transpose()?;
    let now = laravel::now();
    let expires_at = now.plus(90.days()).timestamp();
    db::transaction(async |tx| {
        db::table(TABLE)
            .insert(values! {
                "id": &id, "scope_id": scope.key(), "owner_id": user.id, "label": &form.label,
                "purpose": &form.purpose, "token_hash": token_hash.as_deref(),
                "signing_key": signing_key.as_deref(), "created_at": now.timestamp(),
                "expires_at": expires_at,
            })
            .await?;
        audit::record(
            tx,
            scope,
            user.id,
            "issue",
            "api_credential",
            &id,
            json!({ "purpose": form.purpose }),
        )
        .await
    })
    .await?;

    let credential = if is_webhook { secret } else { format!("{id}.{secret}") };
    Ok((
        StatusCode::CREATED,
        Json(json!({ "credential": credential, "id": id, "purpose": form.purpose, "expires_at": expires_at })),
    )
        .into_response()
        .with_header(header::CACHE_CONTROL, "private, no-store"))
}

async fn revoke(user: Authenticated<User>, session: Session, Params(id): Params<String>) -> laravel::Result<Redirect> {
    let scope = tenancy::authorize(&user, &session).await?;
    access::require(&user, scope, MANAGE).await?;
    db::transaction(async |tx| {
        let updated = own_tokens(scope, user.id)
            .filter(col("id").eq(&id))
            .filter(col("revoked_at").is_null())
            .update(values! {
                "revoked_at": laravel::now().timestamp(),
                "token_hash": None::<String>, "signing_key": None::<String>,
            })
            .await?;
        if updated != 1 {
            return Err(laravel::abort(404));
        }
        audit::record(tx, scope, user.id, "revoke", "api_credential", &id, json!({})).await
    })
    .await?;
    Ok(Redirect::to("/settings/api-tokens"))
}

fn live_credentials(purpose: &str) -> Builder {
    db::table(TABLE)
        .use_write_connection()
        .filter(col("purpose").eq(purpose))
        .filter(col("revoked_at").is_null())
        .filter(col("expires_at").gt(laravel::now().timestamp()))
}

fn digest(bytes: &[u8]) -> String {
    super::sha256_hex(bytes)
}

fn split_bearer(token: &str) -> Option<(&str, &str)> {
    let (id, secret) = token.split_once('.')?;
    (id.len() == 36
        && Uuid::parse_str(id).is_ok()
        && secret.len() == 64
        && secret.bytes().all(|byte| byte.is_ascii_alphanumeric()))
    .then_some((id, secret))
}

async fn documents_index(Query(query): Query<PageQuery>, request: Request) -> Response {
    api_response(documents_payload(&request, query).await)
}

async fn documents_payload(request: &Request, query: PageQuery) -> laravel::Result<(StatusCode, Value)> {
    let (id, secret) = request.bearer_token().and_then(split_bearer).or_abort(401)?;
    let (scope_id, owner_id) = live_credentials("documents.read")
        .filter(col("id").eq(id) & col("token_hash").eq(digest(secret.as_bytes())))
        .select(["scope_id", "owner_id"])
        .first::<(i64, i64)>()
        .await?
        .or_abort(401)?;
    let user = User::find(owner_id).await?.or_abort(401)?;
    let scope = tenancy::authorize_stored(&user, scope_id).await?;
    let list = db::transaction(async |tx| {
        tenancy::set_database_scope(tx, scope.key()).await?;
        access::require(&user, scope, "documents.read").await?;
        documents::list(scope, query.page.unwrap_or(1)).await
    })
    .await?;
    Ok((
        StatusCode::OK,
        json!({
            "data": list.items, "pagination": { "page": list.page, "per_page": list.per_page, "total": list.total }
        }),
    ))
}

fn api_response(result: laravel::Result<(StatusCode, Value)>) -> Response {
    let (status, body) = match result {
        Ok(value) => value,
        Err(error) => {
            let status = error.status();
            let code = match status {
                StatusCode::BAD_REQUEST => "bad_request",
                StatusCode::UNAUTHORIZED => "invalid_credentials",
                StatusCode::FORBIDDEN => "forbidden",
                StatusCode::NOT_FOUND => "not_found",
                StatusCode::CONFLICT => "event_conflict",
                StatusCode::PAYLOAD_TOO_LARGE => "payload_too_large",
                StatusCode::UNPROCESSABLE_ENTITY => "invalid_payload",
                _ => "server_error",
            };
            if status.is_server_error() {
                tracing::error!(%error, "External API request failed");
            }
            (
                status,
                json!({ "error": { "code": code, "message": status.canonical_reason().unwrap_or("Request failed") } }),
            )
        }
    };
    let response = (status, Json(body))
        .into_response()
        .with_header(header::CACHE_CONTROL, "private, no-store");
    if status == StatusCode::UNAUTHORIZED {
        response.with_header(header::WWW_AUTHENTICATE, "Bearer")
    } else {
        response
    }
}

#[cfg(feature = "enterprise")]
#[derive(serde::Deserialize)]
struct WebhookEvent {
    event_id: String,
    topic: String,
}

#[cfg(feature = "enterprise")]
async fn receive(Params(id): Params<String>, request: Request) -> Response {
    api_response(receive_event(&request, &id).await)
}

#[cfg(feature = "enterprise")]
async fn receive_event(request: &Request, id: &str) -> laravel::Result<(StatusCode, Value)> {
    let content = request.content().or_abort(400)?;
    if content.len() > 64 * 1024 {
        return Err(laravel::abort(413));
    }
    let timestamp = request.header("X-Starter-Timestamp").or_abort(401)?;
    let seconds = timestamp.parse::<i64>().map_err(|_| laravel::abort(401))?;
    if laravel::now().timestamp().as_second().abs_diff(seconds) > 300 {
        return Err(laravel::abort(401));
    }
    let signature = request.header("X-Starter-Signature").or_abort(401)?;
    let (scope_id, owner_id, encrypted_key) = live_credentials("webhook")
        .filter(col("id").eq(id))
        .select(["scope_id", "owner_id", "signing_key"])
        .first::<(i64, i64, String)>()
        .await?
        .or_abort(401)?;
    let key = laravel::crypt::decrypt_string(&encrypted_key)?;
    if !verify_signature(key.as_bytes(), timestamp, content, signature) {
        return Err(laravel::abort(401));
    }
    let event: WebhookEvent = serde_json::from_slice(content).map_err(|_| laravel::abort(422))?;
    if !valid_event_name(&event.event_id) || !valid_event_name(&event.topic) {
        return Err(laravel::abort(422));
    }
    let user = User::find(owner_id).await?.or_abort(401)?;
    let scope = tenancy::authorize_stored(&user, scope_id).await?;
    access::require(&user, scope, "enterprise.read").await?;
    let body_sha256 = digest(content);
    let inserted = db::transaction(async |tx| {
        tenancy::set_database_scope(tx, scope.key()).await?;
        let inserted = db::table(INBOX)
            .insert_or_ignore(values! {
                "scope_id": scope_id, "token_id": id, "event_id": &event.event_id,
                "topic": &event.topic, "body_sha256": &body_sha256,
                "received_at": laravel::now().timestamp(),
            })
            .await?;
        if inserted == 1 {
            audit::record(
                tx,
                scope,
                user.id,
                "receive",
                "webhook_event",
                &event.event_id,
                json!({ "topic": event.topic }),
            )
            .await?;
        } else {
            let previous_hash = scope
                .query(INBOX)
                .filter(col("token_id").eq(id) & col("event_id").eq(&event.event_id))
                .select(["body_sha256"])
                .first::<String>()
                .await?
                .or_abort(409)?;
            if previous_hash != body_sha256 {
                return Err(laravel::abort(409));
            }
        }
        Ok(inserted == 1)
    })
    .await?;
    let status = if inserted { StatusCode::ACCEPTED } else { StatusCode::OK };
    Ok((status, json!({ "data": { "accepted": true, "duplicate": !inserted } })))
}

#[cfg(feature = "enterprise")]
fn valid_event_name(value: &str) -> bool {
    !value.is_empty()
        && value.len() <= 96
        && value
            .bytes()
            .all(|byte| byte.is_ascii_alphanumeric() || b"_.:-".contains(&byte))
}

#[cfg(feature = "enterprise")]
fn verify_signature(secret: &[u8], timestamp: &str, content: &[u8], signature: &str) -> bool {
    use hmac::{Hmac, KeyInit, Mac};

    let Some(signature) = signature.strip_prefix("sha256=") else {
        return false;
    };
    if signature.len() != 64 || !signature.is_ascii() {
        return false;
    }
    let mut bytes = [0; 32];
    for (offset, byte) in bytes.iter_mut().enumerate() {
        let Ok(decoded) = u8::from_str_radix(&signature[offset * 2..offset * 2 + 2], 16) else {
            return false;
        };
        *byte = decoded;
    }
    let Ok(mut mac) = Hmac::<Sha256>::new_from_slice(secret) else {
        return false;
    };
    mac.update(timestamp.as_bytes());
    mac.update(b".");
    mac.update(content);
    mac.verify_slice(&bytes).is_ok()
}

#[cfg(test)]
mod tests {
    use super::split_bearer;

    #[test]
    fn validates_credential_shape_before_querying() {
        let id = uuid::Uuid::new_v4().to_string();
        assert!(split_bearer(&format!("{id}.{}", "X".repeat(64))).is_some());
        assert!(split_bearer(&format!("{id}.{}", ".".repeat(64))).is_none());
        assert!(split_bearer("unknown").is_none());
    }
}
