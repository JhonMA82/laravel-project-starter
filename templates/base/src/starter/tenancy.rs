//! Server-resolved workspace scope. HTTP handlers, APIs and workers obtain a scope before
//! querying tenant-owned resources. Standalone profiles use scope 0.

use laravel::db::{self, AnyTransaction, Builder, col};
use laravel::prelude::{Router, Session};
use serde::Serialize;

use crate::models::User;

#[cfg(feature = "tenancy")]
mod organization;

#[cfg(feature = "tenancy")]
const ACTIVE_KEY: &str = "starter.active_organization";

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub struct Scope(i64);

impl Scope {
    pub const fn global() -> Self {
        Self(0)
    }

    pub fn organization_id(self) -> Option<i64> {
        (self.0 > 0).then_some(self.0)
    }

    /// The non-null database boundary for every scoped table and composite key.
    pub fn key(self) -> i64 {
        self.0
    }

    /// Query a table that has a non-null scope_id populated at creation time.
    pub fn query(self, table: &str) -> Builder {
        db::table(table).filter(col("scope_id").eq(self.key()))
    }

    pub async fn is_owner(self, user_id: i64) -> laravel::Result<bool> {
        #[cfg(feature = "tenancy")]
        if let Some(organization_id) = self.organization_id() {
            return db::table("organizations")
                .filter(col("id").eq(organization_id) & col("owner_id").eq(user_id) & col("suspended").eq(false))
                .use_write_connection()
                .exists()
                .await;
        }
        let _ = user_id;
        Ok(false)
    }
}

#[derive(Debug, Clone, Serialize)]
pub struct OrganizationChoice {
    pub id: i64,
    pub name: String,
}

pub const fn enabled() -> bool {
    cfg!(feature = "tenancy")
}

pub fn routes(route: &mut Router) {
    #[cfg(feature = "tenancy")]
    organization::routes(route);
    #[cfg(not(feature = "tenancy"))]
    let _ = route;
}

pub async fn choices(user_id: i64) -> laravel::Result<Vec<OrganizationChoice>> {
    #[cfg(feature = "tenancy")]
    {
        Ok(db::table("organization_memberships")
            .join(
                "organizations",
                col("organizations.id").eq(col("organization_memberships.organization_id")),
            )
            .filter(col("organization_memberships.user_id").eq(user_id) & col("organizations.suspended").eq(false))
            .select(["organizations.id", "organizations.name"])
            .use_write_connection()
            .order_by("organizations.name")
            .get::<(i64, String)>()
            .await?
            .into_iter()
            .map(|(id, name)| OrganizationChoice { id, name })
            .collect())
    }
    #[cfg(not(feature = "tenancy"))]
    {
        let _ = user_id;
        Ok(Vec::new())
    }
}

#[derive(Debug, Serialize)]
pub struct SharedOrganizations {
    pub organizations: Vec<OrganizationChoice>,
    pub tenant: Option<OrganizationChoice>,
}

pub async fn shared(user: &User, session: &Session) -> laravel::Result<SharedOrganizations> {
    #[cfg(feature = "tenancy")]
    {
        let organizations = if user.active {
            choices(user.id).await?
        } else {
            Vec::new()
        };
        let selected: Option<i64> = session.get(ACTIVE_KEY);
        let tenant = selected
            .and_then(|id| organizations.iter().find(|org| org.id == id))
            .or_else(|| (organizations.len() == 1).then(|| &organizations[0]))
            .cloned();
        Ok(SharedOrganizations { organizations, tenant })
    }
    #[cfg(not(feature = "tenancy"))]
    {
        let _ = (user, session);
        Ok(SharedOrganizations {
            organizations: Vec::new(),
            tenant: None,
        })
    }
}

pub async fn active(user: &User, session: &Session) -> laravel::Result<Option<Scope>> {
    if !user.active {
        return Ok(None);
    }
    if !enabled() {
        return Ok(Some(Scope::global()));
    }
    Ok(shared(user, session).await?.tenant.map(|tenant| Scope(tenant.id)))
}

/// Resolve the active scope of a web request. Account activity is checked by the auth policy.
pub async fn authorize(user: &User, session: &Session) -> laravel::Result<Scope> {
    active(user, session).await?.ok_or_else(|| laravel::abort(403))
}

/// Resolve a previously recorded scope and revalidate membership at execution time.
pub async fn authorize_stored(user: &User, scope_id: i64) -> laravel::Result<Scope> {
    laravel::abort_unless(user.active, 403)?;
    #[cfg(feature = "tenancy")]
    if scope_id > 0 && organization::has_membership(user.id, scope_id).await? {
        return Ok(Scope(scope_id));
    }
    #[cfg(not(feature = "tenancy"))]
    if scope_id == 0 {
        let _ = user;
        return Ok(Scope::global());
    }
    Err(laravel::abort(403))
}

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize)]
#[serde(rename_all = "snake_case")]
pub enum Meter {
    Members,
    Customers,
    Documents,
    DocumentBytes,
}

#[cfg(feature = "tenancy")]
impl Meter {
    const ALL: [Self; 4] = [Self::Members, Self::Customers, Self::Documents, Self::DocumentBytes];

    const fn code(self) -> &'static str {
        match self {
            Self::Members => "members",
            Self::Customers => "customers",
            Self::Documents => "documents",
            Self::DocumentBytes => "document_bytes",
        }
    }
}

/// Reserve capacity inside the same transaction as the resource insertion.
pub async fn reserve(tx: &mut AnyTransaction<'_>, scope: Scope, meter: Meter, units: i64) -> laravel::Result<()> {
    #[cfg(feature = "tenancy")]
    if let Some(id) = scope.organization_id() {
        return organization::reserve(tx, id, meter, units).await;
    }
    let _ = (tx, scope, meter, units);
    Ok(())
}

/// Release capacity inside the same transaction as removal.
pub async fn release(tx: &mut AnyTransaction<'_>, scope: Scope, meter: Meter, units: i64) -> laravel::Result<()> {
    #[cfg(feature = "tenancy")]
    if let Some(id) = scope.organization_id() {
        return organization::release(tx, id, meter, units).await;
    }
    let _ = (tx, scope, meter, units);
    Ok(())
}
