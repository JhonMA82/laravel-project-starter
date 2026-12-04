//! Reference module combining scoped CRUD with contacts, documents and activity.

use laravel::db::{self, AnyTransaction, col};
use laravel::inertia::{self, Page, props};
use laravel::prelude::*;
use laravel::validation::ValidRequest;
use serde::Serialize;
use serde_json::{Value, json};

use super::{
    access, audit, documents, notifications,
    resources::{self, Field, Kind, Resource},
    tenancy::Scope,
};
use crate::models::User;

const TABLE: &str = "customers";

pub static RESOURCE: Resource = Resource {
    key: TABLE,
    label: "Customers",
    table: TABLE,
    base_path: "/customers",
    tenant_scoped: true,
    auditable: true,
    fields: &[
        Field {
            name: "name",
            label: "Name",
            kind: Kind::String,
            required: true,
            searchable: true,
            filterable: false,
            sortable: true,
            unique: false,
        },
        Field {
            name: "email",
            label: "Email",
            kind: Kind::Email,
            required: true,
            searchable: true,
            filterable: false,
            sortable: true,
            unique: true,
        },
        Field {
            name: "status",
            label: "Status",
            kind: Kind::Enum(&["active", "inactive"]),
            required: true,
            searchable: false,
            filterable: true,
            sortable: true,
            unique: false,
        },
    ],
};

pub fn routes(route: &mut Router) {
    resources::register(route, &RESOURCE);
    route.post("/customers/{id}/contacts", add_contact);
    route.patch("/customers/{id}/contacts/{contact}", edit_contact);
    route.delete("/customers/{id}/contacts/{contact}", delete_contact);
    route.post("/customers/{id}/documents", attach);
    route.get("/customers/{id}/documents/{document}", download);
    route.delete("/customers/{id}/documents/{document}", remove_document);
}

#[derive(db::FromRow, Serialize)]
struct Contact {
    id: i64,
    name: String,
    email: String,
}

pub async fn detail(user: &User, scope: Scope, id: i64, customer: Value) -> laravel::Result<Page> {
    let resource_id = id.to_string();
    let contacts = scope
        .query("customer_contacts")
        .filter(col("customer_id").eq(id))
        .select(["id", "name", "email"])
        .order_by("id")
        .limit(100)
        .get::<Contact>()
        .await?;
    let can_read_documents = access::allows(user, scope, "documents.read").await?;
    let files = if can_read_documents {
        documents::list_for_target(scope, TABLE, &resource_id).await?
    } else {
        Vec::new()
    };
    let history = if access::allows(user, scope, "audit.read").await? {
        scope
            .query("audit_events")
            .filter(col("resource").eq(TABLE) & col("resource_id").eq(&resource_id))
            .select(["action", "occurred_at"])
            .order_by(col("id").desc())
            .limit(25)
            .get::<(String, laravel::time::Timestamp)>()
            .await?
            .into_iter()
            .map(|(action, date)| json!({"action": action, "occurred_at": date}))
            .collect::<Vec<_>>()
    } else {
        Vec::new()
    };
    let can_update = access::allows(user, scope, "customers.update").await?;
    let can_attach = can_update && access::allows(user, scope, "documents.create").await?;
    let can_remove_file = can_update && access::allows(user, scope, "documents.delete").await?;
    let can_delete = access::allows(user, scope, "customers.delete").await?;
    Ok(inertia::render(
        "Starter/Customer",
        props! {
            customer, contacts, files, history, can_update, can_attach, can_remove_file, can_delete,
        },
    ))
}

#[laravel::input]
#[validate(authenticated)]
struct ContactForm {
    #[validate(required, max_length(180))]
    name: String,
    #[transform(lowercase)]
    #[validate(required, email, max_length(254))]
    email: String,
}

pub(super) async fn lock_customer(tx: &mut AnyTransaction<'_>, scope: Scope, id: i64) -> laravel::Result<()> {
    let scope_id = scope.key();
    let row = if matches!(tx.driver(), db::Driver::Postgres) {
        db::query!(
            tx,
            "SELECT id FROM customers WHERE scope_id = {scope_id} AND id = {id} FOR UPDATE"
        )
        .select_one()
        .await?
    } else {
        db::query!(
            tx,
            "UPDATE customers SET id = id WHERE scope_id = {scope_id} AND id = {id} RETURNING id"
        )
        .select_one()
        .await?
    };
    row.or_abort(404)?;
    Ok(())
}

pub async fn ensure_deletable(tx: &mut AnyTransaction<'_>, scope: Scope, id: i64) -> laravel::Result<()> {
    lock_customer(tx, scope, id).await?;
    let id = id.to_string();
    let scope_id = scope.key();
    if db::query!(tx, "SELECT id FROM starter_documents WHERE scope_id = {scope_id} AND target_type = 'customers' AND target_id = {id} LIMIT 1")
        .select_one().await?.is_some()
    {
        return Err(laravel::abort_with(409, "Remove the customer's documents before deleting this record."));
    }
    Ok(())
}

pub async fn notify_created(scope: Scope, user: i64, id: i64) -> laravel::Result<()> {
    notifications::enqueue(
        user,
        scope.key(),
        format!("customers.created:{id}"),
        "Customer created".to_owned(),
        format!("Customer #{id} has been added to the workspace."),
    )
    .await
}

async fn add_contact(user: Authenticated<User>, form: ValidRequest<ContactForm>) -> laravel::Result<Redirect> {
    let request = form.request();
    let id = request.route_as("id")?;
    let scope = RESOURCE.authorize(request, &user, "update").await?;
    let scope_id = scope.key();
    db::transaction(async |tx| {
        lock_customer(tx, scope, id).await?;
        let name = form.name.as_str();
        let email = form.email.as_str();
        db::query!(tx, "INSERT INTO customer_contacts (scope_id, customer_id, name, email) VALUES ({scope_id}, {id}, {name}, {email})")
            .insert().await?;
        audit::record(tx, scope, user.id, "contact.create", TABLE, &id.to_string(), json!({})).await
    }).await?;
    Ok(Redirect::to(format!("/customers/{id}")))
}

async fn edit_contact(user: Authenticated<User>, form: ValidRequest<ContactForm>) -> laravel::Result<Redirect> {
    let request = form.request();
    let id: i64 = request.route_as("id")?;
    let contact: i64 = request.route_as("contact")?;
    let scope = RESOURCE.authorize(request, &user, "update").await?;
    let scope_id = scope.key();
    db::transaction(async |tx| {
        let name = form.name.as_str();
        let email = form.email.as_str();
        let rows = db::query!(tx, "UPDATE customer_contacts SET name = {name}, email = {email} WHERE scope_id = {scope_id} AND customer_id = {id} AND id = {contact}").update().await?;
        laravel::abort_unless(rows == 1, 404)?;
        audit::record(tx, scope, user.id, "contact.update", TABLE, &id.to_string(), json!({"contact": contact})).await
    }).await?;
    Ok(Redirect::to(format!("/customers/{id}")))
}

async fn delete_contact(user: Authenticated<User>, request: Request) -> laravel::Result<Redirect> {
    let id: i64 = request.route_as("id")?;
    let contact: i64 = request.route_as("contact")?;
    let scope = RESOURCE.authorize(&request, &user, "update").await?;
    let scope_id = scope.key();
    db::transaction(async |tx| {
        let rows = db::query!(
            tx,
            "DELETE FROM customer_contacts WHERE scope_id = {scope_id} AND customer_id = {id} AND id = {contact}"
        )
        .delete()
        .await?;
        laravel::abort_unless(rows == 1, 404)?;
        audit::record(
            tx,
            scope,
            user.id,
            "contact.delete",
            TABLE,
            &id.to_string(),
            json!({"contact": contact}),
        )
        .await
    })
    .await?;
    Ok(Redirect::to(format!("/customers/{id}")))
}

async fn attach(user: Authenticated<User>, form: ValidRequest<documents::UploadForm>) -> laravel::Result<Redirect> {
    let request = form.request();
    let id: i64 = request.route_as("id")?;
    let scope = RESOURCE.authorize(request, &user, "update").await?;
    RESOURCE.record(scope, id).await?;
    access::require(&user, scope, "documents.create").await?;
    documents::attach(&form.file, &user, scope, Some((TABLE, &id.to_string()))).await?;
    Ok(Redirect::to(format!("/customers/{id}")))
}

async fn download(user: Authenticated<User>, request: Request) -> laravel::Result<Response> {
    let id: i64 = request.route_as("id")?;
    let scope = RESOURCE.authorize(&request, &user, "read").await?;
    RESOURCE.record(scope, id).await?;
    access::require(&user, scope, "documents.read").await?;
    documents::download_for_target(scope, TABLE, &id.to_string(), request.route("document").or_abort(404)?).await
}

async fn remove_document(user: Authenticated<User>, request: Request) -> laravel::Result<Redirect> {
    let id: i64 = request.route_as("id")?;
    let scope = RESOURCE.authorize(&request, &user, "update").await?;
    RESOURCE.record(scope, id).await?;
    access::require(&user, scope, "documents.delete").await?;
    documents::remove_for_target(
        &user,
        scope,
        TABLE,
        &id.to_string(),
        request.route("document").or_abort(404)?,
    )
    .await?;
    Ok(Redirect::to(format!("/customers/{id}")))
}
