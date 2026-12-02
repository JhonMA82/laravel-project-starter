use std::fmt::Write;

use laravel::auth::Authenticate;
use laravel::db::{self, Builder, col, values};
use laravel::http::header;
use laravel::inertia::{self, Page, props};
use laravel::prelude::*;
use laravel::queue::{Queueable, job};
use laravel::schedule::{self, Schedule};
use laravel::storage;
use laravel::time::Timestamp;
use laravel::workflow::{self, Run, workflow};
use serde::Serialize;
use serde_json::json;
use uuid::Uuid;

use crate::models::User;
use crate::starter::{
    access, account, audit, external_api, notifications,
    tenancy::{self, Scope},
};

const APPROVALS: &str = "starter_approvals";
const EXPORTS: &str = "starter_exports";
const EXPORT_LIMIT: u64 = 5000;

const READ: &str = "enterprise.read";
const EXPORT: &str = "enterprise.export";
const APPROVE: &str = "enterprise.approve";

pub fn routes(route: &mut Router) {
    route
        .middleware(Authenticate)
        .middleware(account::require_verified)
        .group(|route| {
            route.get("/enterprise", index);
            route.post("/enterprise/approvals", request_approval);
            route.post("/enterprise/approvals/{id}/decision", record_decision);
            route.post("/enterprise/exports", request_documents_export);
            route.get("/enterprise/exports/{id}/download", download_export);
        });
}

async fn index(user: Authenticated<User>, session: Session) -> laravel::Result<Page> {
    let scope = tenancy::authorize(&user, &session).await?;
    access::require(&user, scope, READ).await?;
    let can_approve = access::allows(&user, scope, APPROVE).await?;
    let can_export =
        access::allows(&user, scope, EXPORT).await? && access::allows(&user, scope, "documents.read").await?;

    let approvals = scope
        .query(APPROVALS)
        .select(["id", "title", "status", "run_id", "created_at"])
        .latest("created_at")
        .limit(50)
        .get::<(String, String, String, Option<String>, Timestamp)>()
        .await?
        .into_iter()
        .map(|(id, title, status, run_id, created_at)| ApprovalView {
            id,
            title,
            status,
            run_id,
            created_at,
        })
        .collect::<Vec<_>>();
    let exports = scope
        .query(EXPORTS)
        .filter(col("actor_id").eq(user.id))
        .select(["id", "resource", "status", "row_count", "truncated", "created_at"])
        .latest("created_at")
        .limit(50)
        .get::<(String, String, String, Option<i64>, bool, Timestamp)>()
        .await?
        .into_iter()
        .map(|(id, resource, status, row_count, truncated, created_at)| ExportView {
            id,
            resource,
            status,
            row_count,
            truncated,
            created_at,
        })
        .collect::<Vec<_>>();
    let webhooks = scope
        .query(external_api::INBOX)
        .select(["token_id", "event_id", "topic", "received_at"])
        .latest("received_at")
        .limit(50)
        .get::<(String, String, String, Timestamp)>()
        .await?
        .into_iter()
        .map(|(token_id, event_id, topic, received_at)| WebhookView {
            token_id,
            event_id,
            topic,
            received_at,
        })
        .collect::<Vec<_>>();
    Ok(inertia::render(
        "Starter/Enterprise",
        props! {
            approvals, exports, webhooks, can_approve, can_export
        },
    ))
}

#[derive(Serialize)]
struct ApprovalView {
    id: String,
    title: String,
    status: String,
    run_id: Option<String>,
    created_at: Timestamp,
}

#[derive(Serialize)]
struct ExportView {
    id: String,
    resource: String,
    status: String,
    row_count: Option<i64>,
    truncated: bool,
    created_at: Timestamp,
}

#[derive(Serialize)]
struct WebhookView {
    token_id: String,
    event_id: String,
    topic: String,
    received_at: Timestamp,
}

#[laravel::input]
#[validate(authenticated)]
struct NewApproval {
    #[validate(required, max_length(180))]
    title: String,
}

#[laravel::input]
#[validate(authenticated)]
struct ApprovalDecision {
    decision: String,
}

async fn request_approval(
    user: Authenticated<User>,
    session: Session,
    Valid(form): Valid<NewApproval>,
) -> laravel::Result<Redirect> {
    let scope = tenancy::authorize(&user, &session).await?;
    access::require(&user, scope, READ).await?;
    let id = Uuid::new_v4().to_string();
    db::transaction(async |tx| {
        let now = laravel::now().timestamp();
        db::table(APPROVALS)
            .insert(values! {
                "id": &id, "scope_id": scope.key(), "requester_id": user.id,
                "title": &form.title, "status": "requested", "created_at": now, "updated_at": now,
            })
            .await?;
        audit::record(tx, scope, user.id, "request", "report_approval", &id, json!({})).await
    })
    .await?;
    if let Err(error) = start_approval(scope.key(), id).await {
        tracing::warn!(%error, "The scheduler will retry starting the approval");
    }
    Ok(Redirect::to("/enterprise").with("status", "Approval requested."))
}

async fn record_decision(
    user: Authenticated<User>,
    session: Session,
    Params(id): Params<String>,
    Valid(form): Valid<ApprovalDecision>,
) -> laravel::Result<Redirect> {
    let scope = tenancy::authorize(&user, &session).await?;
    access::require(&user, scope, APPROVE).await?;
    let decision = match form.decision.as_str() {
        "approved" => "approved",
        "rejected" => "rejected",
        _ => return Err(laravel::abort(422)),
    };
    db::transaction(async |tx| {
        let query = scope.query(APPROVALS).filter(col("id").eq(&id));
        let updated = query
            .clone()
            .filter(col("status").eq("waiting"))
            .update(values! {
                "decision": decision, "reviewer_id": user.id,
                "status": "deciding", "updated_at": laravel::now().timestamp(),
            })
            .await?;
        if updated == 0 {
            return Err(laravel::abort(if query.exists().await? { 409 } else { 404 }));
        }
        audit::record(
            tx,
            scope,
            user.id,
            "decide",
            "report_approval",
            &id,
            json!({ "decision": decision }),
        )
        .await
    })
    .await?;
    if let Err(error) = workflow::resume(approval_token(scope.key(), &id), ()).await {
        tracing::warn!(%error, "The scheduler will retry the approval decision");
    }
    Ok(Redirect::to("/enterprise").with("status", "Decision recorded."))
}

fn approval_token(scope_id: i64, id: &str) -> String {
    format!("starter.approvals.{scope_id}.{id}")
}

fn approval_query(scope_id: i64, id: &str) -> Builder {
    db::table(APPROVALS).filter(col("scope_id").eq(scope_id) & col("id").eq(id))
}

async fn start_approval(scope_id: i64, id: String) -> laravel::Result<()> {
    let query = approval_query(scope_id, &id);
    if !query.clone().filter(col("status").eq("requested")).exists().await? {
        return Ok(());
    }
    let token = approval_token(scope_id, &id);
    let run = ReportApproval { scope_id, id }.start().unique(token).await?;
    query
        .update(values! { "run_id": run.id().to_string(), "updated_at": laravel::now().timestamp() })
        .await?;
    Ok(())
}

#[derive(Queueable)]
pub struct ReportApproval {
    scope_id: i64,
    id: String,
}

#[workflow(name = "starter.report.approval.v1")]
impl ReportApproval {
    async fn handle(self, run: &Run) -> laravel::Result<()> {
        let query = approval_query(self.scope_id, &self.id);
        run.step("request review", async {
            let requester_id = query
                .clone()
                .select(["requester_id"])
                .first::<i64>()
                .await?
                .or_abort(404)?;
            authorize_actor(requester_id, self.scope_id, READ).await?;
            query
                .clone()
                .filter(col("status").eq("requested"))
                .update(values! { "status": "waiting", "updated_at": laravel::now().timestamp() })
                .await?;
            Ok(())
        })
        .await?;

        run.wait_for::<()>(approval_token(self.scope_id, &self.id)).await?;

        run.step(
            "apply recorded decision",
            db::transaction(async |_| {
                let (requester_id, decision) = query
                    .clone()
                    .filter(col("status").eq("deciding"))
                    .select(["requester_id", "decision"])
                    .first::<(i64, String)>()
                    .await?
                    .or_abort(409)?;
                query
                    .clone()
                    .filter(col("status").eq("deciding"))
                    .update(values! { "status": &decision, "updated_at": laravel::now().timestamp() })
                    .await?;
                notifications::enqueue(
                    requester_id,
                    self.scope_id,
                    format!("report.approval.{}", self.id),
                    "Report approval decided".into(),
                    format!("Your report approval was {decision}."),
                )
                .await?;
                Ok(())
            }),
        )
        .await
    }

    async fn failed(self, _error: &laravel::Error) -> laravel::Result<()> {
        approval_query(self.scope_id, &self.id)
            .filter(col("status").is_in(["requested", "waiting", "deciding"]))
            .update(values! { "status": "failed", "updated_at": laravel::now().timestamp() })
            .await?;
        Ok(())
    }
}

async fn authorize_actor(actor_id: i64, scope_id: i64, permission: &str) -> laravel::Result<(User, Scope)> {
    let user = User::find(actor_id).await?.or_abort(403)?;
    let scope = tenancy::authorize_stored(&user, scope_id).await?;
    access::require(&user, scope, permission).await?;
    Ok((user, scope))
}

async fn request_documents_export(user: Authenticated<User>, session: Session) -> laravel::Result<Redirect> {
    let scope = tenancy::authorize(&user, &session).await?;
    access::require(&user, scope, EXPORT).await?;
    access::require(&user, scope, "documents.read").await?;
    let id = Uuid::new_v4().to_string();
    let disk = laravel::config().filesystems.default.clone();
    if !matches!(disk.as_str(), "local" | "s3") {
        return Err(laravel::abort_with(500, "Exports require a private local or S3 disk."));
    }
    let key = format!("scopes/{}/exports/{id}.csv", scope.key());
    db::transaction(async |tx| {
        let now = laravel::now().timestamp();
        db::table(EXPORTS)
            .insert(values! {
                "id": &id, "scope_id": scope.key(), "actor_id": user.id,
                "resource": "documents", "status": "pending", "disk": &disk, "object_key": &key,
                "created_at": now, "updated_at": now,
            })
            .await?;
        audit::record(
            tx,
            scope,
            user.id,
            "request",
            "export",
            &id,
            json!({ "resource": "documents" }),
        )
        .await
    })
    .await?;
    dispatch_export(scope.key(), id).await;
    Ok(Redirect::to("/enterprise").with("status", "Document export queued."))
}

async fn download_export(
    user: Authenticated<User>,
    session: Session,
    Params(id): Params<String>,
) -> laravel::Result<Response> {
    let scope = tenancy::authorize(&user, &session).await?;
    access::require(&user, scope, EXPORT).await?;
    access::require(&user, scope, "documents.read").await?;
    let (disk, key) = scope
        .query(EXPORTS)
        .filter(col("id").eq(id) & col("actor_id").eq(user.id) & col("status").eq("ready"))
        .select(["disk", "object_key"])
        .first::<(String, String)>()
        .await?
        .or_abort(404)?;
    Ok(storage::disk(&disk)?
        .download(&key)?
        .name("documents.csv")
        .content_type("text/csv; charset=utf-8")
        .into_response()
        .with_header(header::CACHE_CONTROL, "private, no-store")
        .with_header(header::X_CONTENT_TYPE_OPTIONS, "nosniff"))
}

async fn dispatch_export(scope_id: i64, id: String) {
    if let Err(error) = (ExportDocuments { scope_id, id }).dispatch().await {
        tracing::warn!(%error, scope_id, "The scheduler will retry the export");
    }
}

#[derive(Queueable)]
pub struct ExportDocuments {
    scope_id: i64,
    id: String,
}

#[job(name = "starter.enterprise.export_documents", tries = 3, backoff = [2.seconds(), 20.seconds()])]
impl ExportDocuments {
    async fn handle(self) -> laravel::Result<()> {
        let query = self.query();
        let now = laravel::now();
        let claimed = query
            .clone()
            .filter(col("lease_until").is_null() | col("lease_until").lt(now.timestamp()))
            .update(values! { "lease_until": now.plus(2.minutes()).timestamp() })
            .await?;
        if claimed != 1 {
            return Ok(());
        }
        if let Err(error) = self.write_report(&query).await {
            query.update(values! { "lease_until": None::<Timestamp> }).await?;
            return Err(error);
        }
        Ok(())
    }

    async fn failed(self, _error: &laravel::Error) -> laravel::Result<()> {
        self.query()
            .update(values! {
                "status": "failed", "lease_until": None::<Timestamp>, "updated_at": laravel::now().timestamp()
            })
            .await?;
        Ok(())
    }
}

impl ExportDocuments {
    fn query(&self) -> Builder {
        db::table(EXPORTS)
            .filter(col("scope_id").eq(self.scope_id) & col("id").eq(&self.id) & col("status").eq("pending"))
    }

    async fn write_report(&self, query: &Builder) -> laravel::Result<()> {
        let (actor_id, disk, key) = query
            .clone()
            .select(["actor_id", "disk", "object_key"])
            .first::<(i64, String, String)>()
            .await?
            .or_abort(404)?;
        let (user, scope) = authorize_actor(actor_id, self.scope_id, EXPORT).await?;
        access::require(&user, scope, "documents.read").await?;
        let rows = scope
            .query("starter_documents")
            .filter(col("target_type").is_null() & col("status").eq("ready"))
            .select(["id", "filename", "mime", "size_bytes", "created_at"])
            .order_by("id")
            .limit(EXPORT_LIMIT + 1)
            .get::<(String, String, String, i64, Timestamp)>()
            .await?;
        let limit = EXPORT_LIMIT as usize;
        let truncated = rows.len() > limit;
        let row_count = rows.len().min(limit) as i64;
        let mut csv = String::from("id,filename,mime,size_bytes,created_at\r\n");
        for (id, filename, mime, bytes, created_at) in rows.into_iter().take(limit) {
            let _ = write!(
                csv,
                "{},{},{},{bytes},{}\r\n",
                csv_cell(&id),
                csv_cell(&filename),
                csv_cell(&mime),
                csv_cell(&created_at.to_string())
            );
        }
        storage::disk(&disk)?.put(&key, csv).await?;
        db::transaction(async |tx| {
            query
                .update(values! {
                    "status": "ready", "lease_until": None::<Timestamp>, "row_count": row_count,
                    "truncated": truncated, "updated_at": laravel::now().timestamp(),
                })
                .await?;
            audit::record(
                tx,
                scope,
                actor_id,
                "complete",
                "export",
                &self.id,
                json!({ "row_count": row_count }),
            )
            .await?;
            notifications::enqueue(
                actor_id,
                self.scope_id,
                format!("export.ready.{}", self.id),
                "Export ready".into(),
                "The requested document report is ready for authorized download.".into(),
            )
            .await
        })
        .await
    }
}

fn csv_cell(value: &str) -> String {
    let first = value.trim_start_matches(' ').chars().next();
    let prefix = if matches!(first, Some('=' | '+' | '-' | '@' | '\t' | '\r' | '\n')) {
        "'"
    } else {
        ""
    };
    format!("\"{prefix}{}\"", value.replace('"', "\"\""))
}

#[schedule::tasks]
fn enterprise_schedule(schedule: &mut Schedule) {
    schedule
        .call(recover_enterprise)
        .name("starter.enterprise.recover")
        .every_minute()
        .without_overlapping();
}

async fn recover_enterprise() -> laravel::Result<()> {
    let approvals = db::table(APPROVALS)
        .filter(col("status").eq("requested") | col("status").eq("deciding"))
        .select(["scope_id", "id", "status"])
        .oldest("updated_at")
        .limit(50)
        .get::<(i64, String, String)>()
        .await?;
    for (scope_id, id, status) in approvals {
        let result = if status == "requested" {
            start_approval(scope_id, id).await
        } else {
            workflow::resume(approval_token(scope_id, &id), ()).await.map(|_| ())
        };
        if let Err(error) = result {
            tracing::warn!(%error, scope_id, "Could not resume approval processing");
        }
    }
    let exports = db::table(EXPORTS)
        .filter(col("status").eq("pending"))
        .filter(col("lease_until").is_null() | col("lease_until").lt(laravel::now().timestamp()))
        .oldest("updated_at")
        .limit(50)
        .select(["scope_id", "id"])
        .get::<(i64, String)>()
        .await?;
    for (scope_id, id) in exports {
        dispatch_export(scope_id, id).await;
    }
    Ok(())
}

#[cfg(test)]
mod tests {
    use super::csv_cell;

    #[test]
    fn export_escapes_csv_and_spreadsheet_formulas() {
        assert_eq!(csv_cell("  =unsafe"), "\"'  =unsafe\"");
        assert_eq!(csv_cell("a,\"b"), "\"a,\"\"b\"");
    }
}
