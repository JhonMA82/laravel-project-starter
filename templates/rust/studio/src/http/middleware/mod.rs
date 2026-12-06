mod handle_inertia_requests;
mod tenant_database;

use laravel::http::{Next, middleware};
use laravel::prelude::*;

pub use handle_inertia_requests::HandleInertiaRequests;
pub use tenant_database::tenant_scope;

#[middleware]
pub async fn request_context(request: Request, next: Next) -> Response {
    if let Some(id) = request.id() {
        laravel::context::add("request_id", id.to_owned());
    }
    next.run(request).await
}
