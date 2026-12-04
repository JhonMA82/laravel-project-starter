use laravel::auth::Authenticate;
use laravel::db::{self, AnyRow, Builder, FromRow, col, values};
use laravel::http::UploadedFile;
use laravel::http::header;
use laravel::inertia::{self, Page, props};
use laravel::prelude::*;
use laravel::queue::{Queueable, job};
use laravel::schedule::{self, Schedule};
use laravel::storage;
use laravel::time::Timestamp;
use serde::Serialize;
use serde_json::json;
use uuid::Uuid;

use crate::models::User;
use crate::starter::{
    access, audit, notifications,
    tenancy::{self, Meter, Scope},
};

const TABLE: &str = "starter_documents";
const MAX_BYTES: u64 = 8 * 1024 * 1024;
const PAGE_SIZE: u64 = 25;

#[laravel::input]
#[validate(authenticated)]
pub struct UploadForm {
    #[validate(required, mimes("pdf", "png", "jpg", "webp"), max_kilobytes(8192))]
    pub file: UploadedFile,
}

#[derive(Serialize)]
pub struct DocumentView {
    pub id: String,
    pub filename: String,
    pub mime: String,
    pub size_bytes: i64,
    pub status: String,
    pub sha256: Option<String>,
    pub created_at: Timestamp,
}

impl FromRow for DocumentView {
    fn from_row(row: &AnyRow) -> laravel::Result<Self> {
        Ok(Self {
            id: row.try_get("id")?,
            filename: row.try_get("filename")?,
            mime: row.try_get("mime")?,
            size_bytes: row.try_get("size_bytes")?,
            status: row.try_get("status")?,
            sha256: row.try_get("sha256")?,
            created_at: row.try_get("created_at")?,
        })
    }
}

#[laravel::query]
struct IndexQuery {
    page: Option<u64>,
}

#[derive(Serialize)]
pub(crate) struct DocumentList {
    pub(crate) items: Vec<DocumentView>,
    pub(crate) page: u64,
    pub(crate) per_page: u64,
    pub(crate) total: u64,
}

pub fn routes(route: &mut Router) {
    route.middleware(Authenticate).group(|route| {
        route.get("/documents", index);
        route.post("/documents", store);
        route.get("/documents/{id}/download", download);
        route.delete("/documents/{id}", destroy);
    });
}

async fn index(user: Authenticated<User>, session: Session, Query(query): Query<IndexQuery>) -> laravel::Result<Page> {
    let scope = tenancy::authorize(&user, &session).await?;
    access::require(&user, scope, "documents.read").await?;
    let documents = list(scope, query.page.unwrap_or(1)).await?;
    let can_upload = access::allows(&user, scope, "documents.create").await?;
    let can_delete = access::allows(&user, scope, "documents.delete").await?;
    Ok(inertia::render(
        "Starter/Documents",
        props! { documents, can_upload, can_delete },
    ))
}

async fn store(
    user: Authenticated<User>,
    session: Session,
    Valid(form): Valid<UploadForm>,
) -> laravel::Result<Redirect> {
    let scope = tenancy::authorize(&user, &session).await?;
    access::require(&user, scope, "documents.create").await?;
    attach(&form.file, &user, scope, None).await?;
    Ok(Redirect::to("/documents").with("status", "Document queued for processing."))
}

async fn download(
    user: Authenticated<User>,
    session: Session,
    Params(id): Params<String>,
) -> laravel::Result<Response> {
    let scope = tenancy::authorize(&user, &session).await?;
    access::require(&user, scope, "documents.read").await?;
    download_document(scope, None, &id).await
}

async fn destroy(user: Authenticated<User>, session: Session, Params(id): Params<String>) -> laravel::Result<Redirect> {
    let scope = tenancy::authorize(&user, &session).await?;
    access::require(&user, scope, "documents.delete").await?;
    remove_document(&user, scope, None, &id).await?;
    Ok(Redirect::to("/documents").with("status", "Document deleted."))
}

fn visible(q: Builder, target: Option<(&str, &str)>) -> Builder {
    let query = q.filter(col("status").ne("deleting"));
    match target {
        Some((kind, id)) => query
            .filter(col("target_type").eq(kind))
            .filter(col("target_id").eq(id)),
        None => query.filter(col("target_type").is_null()),
    }
}

pub(crate) async fn list(scope: Scope, page: u64) -> laravel::Result<DocumentList> {
    let query = visible(scope.query(TABLE), None);
    let total = query.count().await?;
    let page = page.max(1).min(total.div_ceil(PAGE_SIZE).max(1));
    let items = query
        .latest("created_at")
        .order_by("id")
        .for_page(page, PAGE_SIZE)
        .get::<DocumentView>()
        .await?;
    Ok(DocumentList {
        items,
        page,
        per_page: PAGE_SIZE,
        total,
    })
}

pub async fn list_for_target(scope: Scope, kind: &str, id: &str) -> laravel::Result<Vec<DocumentView>> {
    visible(scope.query(TABLE), Some((kind, id)))
        .latest("created_at")
        .order_by("id")
        .limit(100)
        .get()
        .await
}

fn private_disk() -> laravel::Result<String> {
    let name = &laravel::config().filesystems.default;
    match name.as_str() {
        "local" | "s3" => Ok(name.clone()),
        _ => Err(laravel::abort_with(
            500,
            "Documents require a private local or S3 disk.",
        )),
    }
}

fn sanitized_filename(client_name: &str, extension: &str) -> String {
    let stem = client_name
        .rsplit(['/', '\\'])
        .next()
        .unwrap_or_default()
        .rsplit_once('.')
        .map_or(client_name, |(stem, _)| stem);
    let safe: String = stem
        .chars()
        .map(|character| {
            if character.is_alphanumeric() || matches!(character, ' ' | '-' | '_') {
                character
            } else {
                '_'
            }
        })
        .take(150)
        .collect();
    let safe = safe.trim();
    let stem = if safe.is_empty() { "document" } else { safe };
    format!("{stem}.{extension}")
}

pub async fn attach(
    file: &UploadedFile,
    user: &User,
    scope: Scope,
    target: Option<(&str, &str)>,
) -> laravel::Result<String> {
    let (extension, mime) = match file.content_type() {
        Some("application/pdf") => ("pdf", "application/pdf"),
        Some("image/png") => ("png", "image/png"),
        Some("image/jpeg") => ("jpg", "image/jpeg"),
        Some("image/webp") => ("webp", "image/webp"),
        _ => return Err(laravel::abort_with(422, "Unsupported document type.")),
    };
    if file.size() == 0 || file.size() > MAX_BYTES {
        return Err(laravel::abort_with(422, "Invalid file size."));
    }
    let size = i64::try_from(file.size()).map_err(|_| laravel::abort(422))?;
    let id = Uuid::new_v4().to_string();
    let filename = sanitized_filename(file.client_name(), extension);
    let directory = format!("scopes/{}/documents", scope.key());
    let disk_name = private_disk()?;
    let object_key = file
        .store_as(&directory, format!("{id}.{extension}"))
        .disk(&disk_name)
        .await?;
    let (target_type, target_id) = target.unzip();
    let result = db::transaction(async |tx| {
        #[cfg(feature = "customers")]
        if let Some(("customers", value)) = target {
            let id = value.parse::<i64>().ok().or_abort(404)?;
            super::customers::lock_customer(tx, scope, id).await?;
        }
        tenancy::reserve(tx, scope, Meter::Documents, 1).await?;
        tenancy::reserve(tx, scope, Meter::DocumentBytes, size).await?;
        let now = laravel::now().timestamp();
        db::table(TABLE)
            .insert(values! {
                "id": &id, "scope_id": scope.key(), "filename": &filename,
                "uploader_id": user.id, "status": "pending", "mime": mime,
                "target_type": target_type, "target_id": target_id,
                "size_bytes": size, "disk": &disk_name, "object_key": &object_key,
                "created_at": now, "updated_at": now,
            })
            .await?;
        audit::record(
            tx,
            scope,
            user.id,
            "upload",
            "document",
            &id,
            json!({ "mime": mime, "size_bytes": size }),
        )
        .await
    })
    .await;

    if let Err(error) = result {
        if let Err(cleanup_error) = storage::disk(&disk_name)?.delete(&object_key).await {
            tracing::warn!(document = %id, error = %cleanup_error, "Uncommitted document cleanup failed");
        }
        return Err(error);
    }

    dispatch(scope.key(), id.clone()).await;
    Ok(id)
}

pub async fn download_for_target(scope: Scope, kind: &str, id: &str, document_id: &str) -> laravel::Result<Response> {
    download_document(scope, Some((kind, id)), document_id).await
}

async fn download_document(scope: Scope, target: Option<(&str, &str)>, id: &str) -> laravel::Result<Response> {
    let (disk, key, filename, mime) = visible(scope.query(TABLE), target)
        .filter(col("id").eq(id))
        .filter(col("status").eq("ready"))
        .select(["disk", "object_key", "filename", "mime"])
        .first::<(String, String, String, String)>()
        .await?
        .or_abort(404)?;
    Ok(storage::disk(&disk)?
        .download(&key)?
        .name(filename)
        .content_type(mime)
        .into_response()
        .with_header(header::CACHE_CONTROL, "private, no-store")
        .with_header(header::X_CONTENT_TYPE_OPTIONS, "nosniff"))
}

pub async fn remove_for_target(
    user: &User,
    scope: Scope,
    kind: &str,
    id: &str,
    document_id: &str,
) -> laravel::Result<()> {
    remove_document(user, scope, Some((kind, id)), document_id).await
}

async fn remove_document(user: &User, scope: Scope, target: Option<(&str, &str)>, id: &str) -> laravel::Result<()> {
    db::transaction(async |tx| {
        let query = visible(db::table(TABLE).filter(col("scope_id").eq(scope.key())), target)
            .filter(col("id").eq(id) & col("status").ne("deleting"));
        let size = query
            .select(["size_bytes"])
            .lock_for_update()
            .first::<i64>()
            .await?
            .or_abort(404)?;
        let rows = visible(db::table(TABLE).filter(col("scope_id").eq(scope.key())), target)
            .filter(col("id").eq(id) & col("status").ne("deleting"))
            .update(values! { "status": "deleting", "updated_at": laravel::now().timestamp() })
            .await?;
        if rows != 1 {
            return Err(laravel::abort(404));
        }
        tenancy::release(tx, scope, Meter::Documents, 1).await?;
        tenancy::release(tx, scope, Meter::DocumentBytes, size).await?;
        audit::record(tx, scope, user.id, "delete", "document", id, json!({})).await
    })
    .await?;
    dispatch(scope.key(), id.to_owned()).await;
    Ok(())
}

async fn dispatch(scope_id: i64, id: String) {
    if let Err(error) = (ProcessDocument { scope_id, id }).dispatch().await {
        tracing::warn!(%error, scope_id, "The scheduler will retry the document job");
    }
}

#[derive(Queueable)]
pub struct ProcessDocument {
    scope_id: i64,
    id: String,
}

#[job(name = "starter.documents.process", tries = 3, backoff = [2.seconds(), 20.seconds()])]
impl ProcessDocument {
    async fn handle(self) -> laravel::Result<()> {
        let query = db::table(TABLE)
            .filter(col("scope_id").eq(self.scope_id))
            .filter(col("id").eq(&self.id));
        let Some((disk, key, status, uploader)) = query
            .clone()
            .select(["disk", "object_key", "status", "uploader_id"])
            .first::<(String, String, String, i64)>()
            .await?
        else {
            return Ok(());
        };
        match status.as_str() {
            "pending" => {
                let bytes = storage::disk(&disk)?.get_with_limit(&key, MAX_BYTES).await?;
                let digest = super::sha256_hex(&bytes);
                let updated = query
                    .filter(col("status").eq("pending"))
                    .update(values! { "status": "ready", "sha256": digest, "updated_at": laravel::now().timestamp() })
                    .await?;
                if updated == 1 {
                    notifications::enqueue(
                        uploader,
                        self.scope_id,
                        format!("document.ready.{}", self.id),
                        "Document ready".into(),
                        "A private document has finished processing.".into(),
                    )
                    .await?;
                }
            }
            "deleting" => {
                storage::disk(&disk)?.delete(&key).await?;
                query.filter(col("status").eq("deleting")).delete().await?;
            }
            _ => {}
        }
        Ok(())
    }
}

#[schedule::tasks]
fn document_schedule(schedule: &mut Schedule) {
    schedule
        .call(recover_pending)
        .name("starter.documents.recover")
        .every_minute()
        .without_overlapping();
}

async fn recover_pending() -> laravel::Result<()> {
    let items = db::table(TABLE)
        .filter(col("status").eq("pending") | col("status").eq("deleting"))
        .oldest("updated_at")
        .select(["scope_id", "id"])
        .limit(50)
        .get::<(i64, String)>()
        .await?;
    for (scope_id, id) in items {
        dispatch(scope_id, id).await;
    }
    Ok(())
}

#[cfg(test)]
mod tests {
    use super::sanitized_filename;

    #[test]
    fn filenames_never_derive_paths_or_trust_extensions() {
        assert_eq!(
            sanitized_filename("../../private/Facturación.pdf.exe", "pdf"),
            "Facturación_pdf.pdf"
        );
        assert_eq!(sanitized_filename("C:\\imports\\company.xlsx", "png"), "company.png");
    }
}
