use laravel::auth::Auth;
use laravel::db;
use laravel::http::{Next, middleware};
use laravel::prelude::*;

use crate::models::User;
use crate::starter::tenancy;

/// Run an authenticated tenant request inside one transaction whose PostgreSQL session
/// carries the active organization, so row-level security applies to every query.
#[middleware]
pub async fn tenant_scope(auth: Auth<User>, request: Request, next: Next) -> laravel::Result<Response> {
    let Some(user) = auth.user().await? else {
        return Ok(next.run(request).await);
    };
    if !user.active || !tenancy::postgres() {
        return Ok(next.run(request).await);
    }
    let Ok(session) = request.session() else {
        return Ok(next.run(request).await);
    };
    let Some(scope) = tenancy::active(&user, session).await? else {
        return Ok(next.run(request).await);
    };
    if scope.key() <= 0 {
        return Ok(next.run(request).await);
    }
    db::transaction(async |tx| {
        tenancy::set_database_scope(tx, scope.key()).await?;
        Ok(next.run(request).await)
    })
    .await
}
