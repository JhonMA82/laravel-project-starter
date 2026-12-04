//! Demo workspace: supplier contacts, documents and a domain status action.
//! Generated resources stay generic; this file composes them for Procurement.

use laravel::db::{self, FromRow, col};
use laravel::http::UploadedFile;
use laravel::inertia::{self, Page, props};
use laravel::prelude::*;
use laravel::validation::{InvalidInput, Valid, ValidRequest};
use serde::Serialize;
use serde_json::json;

use crate::models::User;
use crate::starter::{access, audit, documents, tenancy};

const SUPPLIERS: &str = "procurement_suppliers";
const CONTACTS: &str = "procurement_supplier_contacts";

#[derive(FromRow, Serialize)]
struct Supplier {
    id: i64,
    name: String,
    email: String,
    status: String,
    notes: Option<String>,
}

#[derive(FromRow, Serialize)]
struct Contact {
    id: i64,
    name: String,
    email: String,
    role: Option<String>,
}

#[laravel::input]
#[validate(authenticated)]
struct ContactForm {
    #[validate(required, max_length(180))]
    name: String,
    #[transform(lowercase)]
    #[validate(required, email, max_length(254))]
    email: String,
    #[validate(max_length(80))]
    role: Option<String>,
}

#[laravel::input]
#[validate(authenticated)]
struct StatusForm {
    #[validate(required, max_length(20))]
    status: String,
}

#[laravel::input]
#[validate(authenticated)]
struct UploadForm {
    #[validate(required, mimes("pdf", "png", "jpg", "webp"), max_kilobytes(8192))]
    file: UploadedFile,
}

pub fn routes(route: &mut Router) {
    route.get("/procurement/suppliers/{id}/workspace", workspace);
    route.post("/procurement/suppliers/{id}/status", set_status);
    route.post("/procurement/suppliers/{id}/contacts", add_contact);
    route.post("/procurement/suppliers/{id}/documents", upload_document);
    route.get(
        "/procurement/suppliers/{id}/documents/{document}/download",
        download_document,
    );
}

async fn workspace(user: Authenticated<User>, request: Request) -> laravel::Result<Page> {
    let id: i64 = request.route_as("id")?;
    let scope = tenancy::authorize(&user, request.session()?).await?;
    access::require(&user, scope, "procurement.suppliers.read").await?;
    let supplier = scope
        .query(SUPPLIERS)
        .filter(col("id").eq(id))
        .limit(1)
        .get::<Supplier>()
        .await?
        .pop()
        .or_abort(404)?;
    let contacts = scope
        .query(CONTACTS)
        .filter(col("supplier_id").eq(id))
        .select(["id", "name", "email", "role"])
        .order_by("id")
        .limit(100)
        .get::<Contact>()
        .await?;
    let can_update = access::allows(&user, scope, "procurement.suppliers.update").await?;
    let can_create_contact = access::allows(&user, scope, "procurement.supplier-contacts.create").await?;
    let can_read_documents = access::allows(&user, scope, "documents.read").await?;
    let files = if can_read_documents {
        documents::list_for_target(scope, "suppliers", &id.to_string()).await?
    } else {
        Vec::new()
    };
    let can_upload = can_update && access::allows(&user, scope, "documents.create").await?;
    Ok(inertia::render(
        "Starter/Generated/SupplierWorkspace",
        props! { supplier, contacts, files, can_update, can_create_contact, can_upload },
    ))
}

async fn set_status(user: Authenticated<User>, form: ValidRequest<StatusForm>) -> laravel::Result<Redirect> {
    let request = form.request();
    let id: i64 = request.route_as("id")?;
    let scope = tenancy::authorize(&user, request.session()?).await?;
    access::require(&user, scope, "procurement.suppliers.update").await?;
    if !matches!(form.status.as_str(), "active" | "suspended") {
        return Err(InvalidInput::new().with("status", "Choose active or suspended.").into());
    }
    let status = form.status.as_str();
    let scope_id = scope.key();
    let now = laravel::now();
    db::transaction(async |tx| {
        let rows = db::query!(
            tx,
            "UPDATE procurement_suppliers SET status = {status}, updated_at = {now} \
             WHERE scope_id = {scope_id} AND id = {id}"
        )
        .update()
        .await?;
        laravel::abort_unless(rows == 1, 404)?;
        audit::record(
            tx,
            scope,
            user.id,
            "supplier.status",
            SUPPLIERS,
            &id.to_string(),
            json!({ "status": status }),
        )
        .await
    })
    .await?;
    Ok(Redirect::to(format!("/procurement/suppliers/{id}/workspace")))
}

async fn add_contact(user: Authenticated<User>, form: ValidRequest<ContactForm>) -> laravel::Result<Redirect> {
    let request = form.request();
    let id: i64 = request.route_as("id")?;
    let scope = tenancy::authorize(&user, request.session()?).await?;
    access::require(&user, scope, "procurement.supplier-contacts.create").await?;
    let scope_id = scope.key();
    let name = form.name.as_str();
    let email = form.email.as_str();
    let role = form.role.clone();
    let now = laravel::now();
    db::transaction(async |tx| {
        let supplier = db::query!(
            tx,
            "SELECT id FROM procurement_suppliers WHERE scope_id = {scope_id} AND id = {id}"
        )
        .select_one()
        .await?;
        supplier.or_abort(404)?;
        db::query!(
            tx,
            "INSERT INTO procurement_supplier_contacts \
             (scope_id, supplier_id, name, email, role, created_at, updated_at) \
             VALUES ({scope_id}, {id}, {name}, {email}, {role}, {now}, {now})"
        )
        .insert()
        .await?;
        audit::record(
            tx,
            scope,
            user.id,
            "contact.create",
            CONTACTS,
            &id.to_string(),
            json!({ "supplier_id": id }),
        )
        .await
    })
    .await?;
    Ok(Redirect::to(format!("/procurement/suppliers/{id}/workspace")))
}

async fn upload_document(
    user: Authenticated<User>,
    session: Session,
    Params(id): Params<i64>,
    Valid(form): Valid<UploadForm>,
) -> laravel::Result<Redirect> {
    let scope = tenancy::authorize(&user, &session).await?;
    access::require(&user, scope, "documents.create").await?;
    documents::attach(&form.file, &user, scope, Some(("suppliers", &id.to_string()))).await?;
    Ok(Redirect::to(format!("/procurement/suppliers/{id}/workspace")))
}

async fn download_document(user: Authenticated<User>, request: Request) -> laravel::Result<Response> {
    let id: i64 = request.route_as("id")?;
    let document: String = request.route_as("document")?;
    let scope = tenancy::authorize(&user, request.session()?).await?;
    access::require(&user, scope, "documents.read").await?;
    documents::download_for_target(scope, "suppliers", &id.to_string(), &document).await
}
