use laravel::auth::{Authenticate, Authenticated};
use laravel::db::{self, AnyTransaction, Builder, col, values};
use laravel::http::middleware::Throttle;
use laravel::http::middleware::ValidateSignature;
use laravel::inertia::{self, Page, props};
use laravel::prelude::*;
use laravel::time::{Timestamp, tz::TimeZone};
use laravel::validation::InvalidInput;
use serde::Serialize;
use serde_json::json;

use crate::models::User;
use crate::starter::{access, audit};

use super::{ACTIVE_KEY, Meter, Scope};

pub(super) fn routes(route: &mut Router) {
    route.get("/organizations", index).middleware(Authenticate);
    route
        .post("/organizations", store)
        .middleware(Authenticate)
        .middleware(Throttle::per_minute(10));
    route.post("/organizations/switch", switch).middleware(Authenticate);
    route
        .get("/organizations/{organization_id}/settings", settings)
        .middleware(Authenticate);
    route
        .patch("/organizations/{organization_id}/settings", update)
        .middleware(Authenticate);
    route
        .post("/organizations/{organization_id}/invitations", invite)
        .middleware(Authenticate)
        .middleware(Throttle::per_minute(10));
    route
        .delete(
            "/organizations/{organization_id}/invitations/{invitation_id}",
            revoke_invitation,
        )
        .middleware(Authenticate);
    route
        .get("/organizations/invitations/{invitation_id}/accept", invitation_page)
        .middleware(Authenticate)
        .middleware(ValidateSignature);
    route
        .post("/organizations/invitations/{invitation_id}/accept", accept_invitation)
        .middleware(Authenticate)
        .middleware(ValidateSignature);
    route
        .delete("/organizations/{organization_id}/members/{user_id}", remove_member)
        .middleware(Authenticate);
    route
        .post("/organizations/{organization_id}/ownership", transfer)
        .middleware(Authenticate);
    route
        .get("/platform/organizations", platform_index)
        .middleware(Authenticate);
    route
        .patch("/platform/organizations/{organization_id}", platform_update)
        .middleware(Authenticate);
}

#[derive(db::FromRow, Serialize)]
struct Organization {
    id: i64,
    owner_id: i64,
    name: String,
    slug: String,
    suspended: bool,
    timezone: String,
    locale: String,
    plan_key: String,
    subscription_state: String,
    period_ends_at: Option<Timestamp>,
}

#[derive(db::FromRow, Serialize)]
struct Member {
    id: i64,
    name: String,
    email: String,
}

#[derive(db::FromRow, Serialize)]
struct Invitation {
    id: i64,
    organization_id: i64,
    email: String,
    expires_at: Timestamp,
}

#[derive(db::FromRow, Serialize)]
struct Usage {
    meter: String,
    used: i64,
    capacity: i64,
}

fn memberships(organization_id: i64) -> Builder {
    db::table("organization_memberships").filter(col("organization_id").eq(organization_id))
}

fn invitations(organization_id: i64) -> Builder {
    db::table("organization_invitations").filter(col("organization_id").eq(organization_id))
}

fn writable_organizations() -> Builder {
    db::table("organizations").use_write_connection()
}

pub(super) async fn has_membership(user_id: i64, organization_id: i64) -> laravel::Result<bool> {
    db::table("organization_memberships")
        .join(
            "organizations",
            col("organizations.id").eq(col("organization_memberships.organization_id")),
        )
        .filter(
            col("organization_memberships.user_id").eq(user_id)
                & col("organization_memberships.organization_id").eq(organization_id)
                & col("organizations.suspended").eq(false),
        )
        .use_write_connection()
        .exists()
        .await
}

async fn owner_scope(user: &User, organization_id: i64) -> laravel::Result<Scope> {
    let scope = super::authorize_stored(user, organization_id).await?;
    let owns = scope.is_owner(user.id).await?;
    laravel::abort_unless(owns, 403)?;
    Ok(scope)
}

fn field_error(field: &str, message: &str) -> laravel::Error {
    let mut invalid = InvalidInput::new();
    invalid.add(field, message);
    invalid.into()
}

#[laravel::input]
#[validate(authenticated)]
struct NewOrganization {
    #[validate(required, max_length(100))]
    name: String,
}

#[laravel::input]
#[validate(authenticated)]
struct TargetOrganization {
    organization_id: i64,
}

#[laravel::input]
#[validate(authenticated)]
struct OrganizationSettings {
    #[validate(required, max_length(100))]
    name: String,
    #[validate(required, max_length(64))]
    timezone: String,
    #[validate(required, max_length(16))]
    locale: String,
}

#[laravel::input]
#[validate(authenticated)]
struct NewInvitation {
    #[validate(required, email, max_length(254))]
    email: String,
}

#[laravel::input]
#[validate(authenticated)]
struct NextOwner {
    user_id: i64,
}

async fn index(Authenticated(user): Authenticated<User>, session: Session) -> laravel::Result<Page> {
    laravel::abort_unless(user.active, 403)?;
    let active_id = super::active(&user, &session).await?.and_then(Scope::organization_id);
    let organizations = writable_organizations()
        .join(
            "organization_memberships",
            col("organizations.id").eq(col("organization_memberships.organization_id")),
        )
        .filter(col("organization_memberships.user_id").eq(user.id))
        .select([
            "organizations.id",
            "organizations.owner_id",
            "organizations.name",
            "organizations.slug",
            "organizations.suspended",
            "organizations.timezone",
            "organizations.locale",
            "organizations.plan_key",
            "organizations.subscription_state",
            "organizations.period_ends_at",
        ])
        .order_by("organizations.name")
        .get::<Organization>()
        .await?;
    let can_create = user.email_verified_at.is_some();

    Ok(inertia::render(
        "Starter/Organizations",
        props! { organizations, active_id, user_id => user.id, can_create },
    ))
}

async fn store(
    Authenticated(user): Authenticated<User>,
    session: Session,
    Valid(form): Valid<NewOrganization>,
) -> laravel::Result<Redirect> {
    laravel::abort_unless(user.active && user.email_verified_at.is_some(), 403)?;
    let name = form.name.trim();
    if name.is_empty() {
        return Err(field_error("name", "Enter a name for the organization."));
    }

    let suffix = laravel::str::random(10).to_ascii_lowercase();
    let slug: String = name.slug().chars().take(60).collect();
    let slug = format!("{}-{suffix}", if slug.is_empty() { "organization" } else { &slug });

    let organization_id = db::transaction(async |tx| {
        let id = writable_organizations()
            .insert_get_id(values! { owner_id: user.id, name: name, slug: slug }, "id")
            .await?;
        memberships(id)
            .insert(values! { organization_id: id, user_id: user.id })
            .await?;

        for meter in Meter::ALL {
            let used = i64::from(meter == Meter::Members);
            let capacity = Plan::Starter.capacity(meter);
            db::table("organization_usage")
                .insert(values! {
                    organization_id: id, meter: meter.code(), used: used, capacity: capacity
                })
                .await?;
        }

        audit::record(
            tx,
            Scope(id),
            user.id,
            "organization.created",
            "organization",
            &id.to_string(),
            json!({}),
        )
        .await?;
        Ok(id)
    })
    .await?;
    session.put(ACTIVE_KEY, organization_id);
    Ok(Redirect::to(format!("/organizations/{organization_id}/settings")).status(303))
}

async fn switch(
    Authenticated(user): Authenticated<User>,
    session: Session,
    Valid(form): Valid<TargetOrganization>,
) -> laravel::Result<Redirect> {
    let scope = super::authorize_stored(&user, form.organization_id).await?;
    session.put(ACTIVE_KEY, scope.key());
    Ok(Redirect::to("/dashboard").status(303))
}

async fn settings(
    Authenticated(user): Authenticated<User>,
    session: Session,
    Params(organization_id): Params<i64>,
) -> laravel::Result<Page> {
    owner_scope(&user, organization_id).await?;
    let organization = writable_organizations()
        .find::<Organization>(organization_id)
        .await?
        .or_abort(404)?;
    let members = memberships(organization_id)
        .join("users", col("organization_memberships.user_id").eq(col("users.id")))
        .select(["users.id", "users.name", "users.email"])
        .order_by("users.name")
        .get::<Member>()
        .await?;
    let pending = invitations(organization_id)
        .filter(col("accepted_at").is_null() & col("revoked_at").is_null() & col("expires_at").gt(laravel::now()))
        .order_by(col("id").desc())
        .limit(100)
        .get::<Invitation>()
        .await?;
    let usage = db::table("organization_usage")
        .filter(col("organization_id").eq(organization_id))
        .order_by("meter")
        .get::<Usage>()
        .await?;
    let invitation_link: Option<String> = session.get("starter.invitation_link");
    let invitation_notice: Option<String> = session.get("starter.invitation_notice");

    Ok(inertia::render(
        "Starter/OrganizationSettings",
        props! {
            organization, members, invitations => pending, usage, invitation_link, invitation_notice
        },
    ))
}

async fn update(
    Authenticated(user): Authenticated<User>,
    Params(organization_id): Params<i64>,
    Valid(form): Valid<OrganizationSettings>,
) -> laravel::Result<Redirect> {
    let scope = owner_scope(&user, organization_id).await?;
    let name = form.name.trim();
    if name.is_empty() {
        return Err(field_error("name", "Enter a name for the organization."));
    }
    if TimeZone::get(&form.timezone).is_err() {
        return Err(field_error(
            "timezone",
            "Enter a valid IANA time zone such as America/Monterrey.",
        ));
    }
    if !matches!(form.locale.as_str(), "en" | "es-MX") {
        return Err(field_error("locale", "Choose English or Spanish (Mexico)."));
    }

    db::transaction(async |tx| {
        let changed = writable_organizations()
            .filter(col("id").eq(organization_id) & col("owner_id").eq(user.id) & col("suspended").eq(false))
            .update(values! { name: name, timezone: &form.timezone, locale: &form.locale, updated_at: laravel::now() })
            .await?;
        laravel::abort_unless(changed == 1, 403)?;
        audit::record(
            tx,
            scope,
            user.id,
            "organization.updated",
            "organization",
            &organization_id.to_string(),
            json!({
                "fields": ["name", "timezone", "locale"]
            }),
        )
        .await
    })
    .await?;

    Ok(Redirect::to(format!("/organizations/{organization_id}/settings")).status(303))
}

async fn invite(
    Authenticated(user): Authenticated<User>,
    session: Session,
    Params(organization_id): Params<i64>,
    Valid(form): Valid<NewInvitation>,
) -> laravel::Result<Redirect> {
    let scope = owner_scope(&user, organization_id).await?;
    let email = form.email.trim().to_ascii_lowercase();
    let expires_at = laravel::now().plus(7.days()).timestamp();
    let invitation_id = db::transaction(async |tx| {
        let existing = memberships(organization_id)
            .join("users", col("organization_memberships.user_id").eq(col("users.id")))
            .filter(col("users.email").eq(&email))
            .exists()
            .await?;
        if existing {
            return Err(field_error(
                "email",
                "This account already belongs to the organization.",
            ));
        }

        invitations(organization_id)
            .filter(col("email").eq(&email) & col("accepted_at").is_null() & col("revoked_at").is_null())
            .update(values! { revoked_at: laravel::now() })
            .await?;
        let id = invitations(organization_id)
            .insert_get_id(
                values! {
                    organization_id: organization_id, invited_by: user.id, email: &email, expires_at: expires_at
                },
                "id",
            )
            .await?;
        audit::record(
            tx,
            scope,
            user.id,
            "invitation.created",
            "invitation",
            &id.to_string(),
            json!({}),
        )
        .await?;
        Ok(id)
    })
    .await?;

    let link = laravel::url::temporary_signed_route(invitation_page, expires_at, invitation_id)?;
    session.flash("starter.invitation_link", &link);
    if laravel::config().mail.default != "log" {
        let message = laravel::mail::Message::new()
            .subject("Organization invitation")
            .text(format!(
                "Sign in with this email address and open your invitation: {link}"
            ));
        if laravel::mail::to(email).send(message).await.is_err() {
            session.flash(
                "starter.invitation_notice",
                "Email delivery failed. Share the signed link directly.",
            );
        }
    }
    Ok(Redirect::to(format!("/organizations/{organization_id}/settings")).status(303))
}

async fn active_invitation(invitation_id: i64, user: &User) -> laravel::Result<Invitation> {
    laravel::abort_unless(user.active && user.email_verified_at.is_some(), 403)?;
    let invite = db::table("organization_invitations")
        .join(
            "organizations",
            col("organizations.id").eq(col("organization_invitations.organization_id")),
        )
        .filter(
            col("organization_invitations.id").eq(invitation_id)
                & col("organization_invitations.email").eq(user.email.to_ascii_lowercase())
                & col("organization_invitations.accepted_at").is_null()
                & col("organization_invitations.revoked_at").is_null()
                & col("organization_invitations.expires_at").gt(laravel::now())
                & col("organizations.suspended").eq(false),
        )
        .select([
            "organization_invitations.id",
            "organization_invitations.organization_id",
            "organization_invitations.email",
            "organization_invitations.expires_at",
        ])
        .use_write_connection()
        .first()
        .await?
        .or_abort(404)?;
    Ok(invite)
}

async fn invitation_page(
    Authenticated(user): Authenticated<User>,
    Params(invitation_id): Params<i64>,
    request: Request,
) -> laravel::Result<Page> {
    let invite = active_invitation(invitation_id, &user).await?;
    let name = writable_organizations()
        .filter(col("id").eq(invite.organization_id))
        .value::<String>("name")
        .await?
        .or_abort(404)?;
    let accept_url = request.full_url();
    Ok(inertia::render(
        "Starter/OrganizationInvite",
        props! { name, accept_url },
    ))
}

async fn accept_invitation(
    Authenticated(user): Authenticated<User>,
    session: Session,
    Params(invitation_id): Params<i64>,
) -> laravel::Result<Redirect> {
    let invite = active_invitation(invitation_id, &user).await?;
    let scope = Scope(invite.organization_id);
    db::transaction(async |tx| {
        let changed = invitations(invite.organization_id)
            .filter(
                col("id").eq(invitation_id)
                    & col("email").eq(user.email.to_ascii_lowercase())
                    & col("accepted_at").is_null()
                    & col("revoked_at").is_null()
                    & col("expires_at").gt(laravel::now()),
            )
            .update(values! { accepted_at: laravel::now() })
            .await?;
        laravel::abort_unless(changed == 1, 404)?;

        let added = memberships(invite.organization_id)
            .insert_or_ignore(values! {
                organization_id: invite.organization_id, user_id: user.id
            })
            .await?;
        if added == 1 {
            super::reserve(tx, scope, Meter::Members, 1).await?;
        }
        audit::record(
            tx,
            scope,
            user.id,
            "invitation.accepted",
            "invitation",
            &invitation_id.to_string(),
            json!({}),
        )
        .await
    })
    .await?;
    session.put(ACTIVE_KEY, invite.organization_id);
    Ok(Redirect::to("/organizations").status(303))
}

async fn revoke_invitation(
    Authenticated(user): Authenticated<User>,
    Params((organization_id, invitation_id)): Params<(i64, i64)>,
) -> laravel::Result<Redirect> {
    let scope = owner_scope(&user, organization_id).await?;
    db::transaction(async |tx| {
        let revoked = invitations(organization_id)
            .filter(col("id").eq(invitation_id) & col("accepted_at").is_null() & col("revoked_at").is_null())
            .update(values! { revoked_at: laravel::now() })
            .await?;
        laravel::abort_unless(revoked == 1, 404)?;
        audit::record(
            tx,
            scope,
            user.id,
            "invitation.revoked",
            "invitation",
            &invitation_id.to_string(),
            json!({}),
        )
        .await
    })
    .await?;
    Ok(Redirect::to(format!("/organizations/{organization_id}/settings")).status(303))
}

async fn remove_member(
    Authenticated(user): Authenticated<User>,
    Params((organization_id, member_id)): Params<(i64, i64)>,
) -> laravel::Result<Redirect> {
    let scope = owner_scope(&user, organization_id).await?;
    laravel::abort_unless(member_id != user.id, 403)?;
    db::transaction(async |tx| {
        lock_owner(organization_id, user.id).await?;
        let removed = memberships(organization_id)
            .filter(col("user_id").eq(member_id))
            .delete()
            .await?;
        laravel::abort_unless(removed == 1, 404)?;
        access::remove_assignments(scope.key(), member_id).await?;
        super::release(tx, scope, Meter::Members, 1).await?;
        audit::record(
            tx,
            scope,
            user.id,
            "membership.removed",
            "user",
            &member_id.to_string(),
            json!({}),
        )
        .await
    })
    .await?;
    Ok(Redirect::to(format!("/organizations/{organization_id}/settings")).status(303))
}

async fn lock_owner(organization_id: i64, user_id: i64) -> laravel::Result<()> {
    let changed = writable_organizations()
        .filter(col("id").eq(organization_id) & col("owner_id").eq(user_id) & col("suspended").eq(false))
        .update(values! { updated_at: laravel::now() })
        .await?;
    laravel::abort_unless(changed == 1, 403)
}

async fn transfer(
    Authenticated(user): Authenticated<User>,
    Params(organization_id): Params<i64>,
    Valid(form): Valid<NextOwner>,
) -> laravel::Result<Redirect> {
    let scope = owner_scope(&user, organization_id).await?;
    if form.user_id == user.id {
        return Err(field_error("user_id", "Choose another member."));
    }
    db::transaction(async |tx| {
        lock_owner(organization_id, user.id).await?;
        let eligible = memberships(organization_id)
            .join("users", col("users.id").eq(col("organization_memberships.user_id")))
            .filter(
                col("user_id").eq(form.user_id)
                    & col("users.active").eq(true)
                    & col("users.email_verified_at").is_not_null(),
            )
            .exists()
            .await?;
        laravel::abort_unless(eligible, 404)?;
        writable_organizations()
            .filter(col("id").eq(organization_id))
            .update(values! { owner_id: form.user_id, updated_at: laravel::now() })
            .await?;
        audit::record(
            tx,
            scope,
            user.id,
            "organization.ownership_transferred",
            "organization",
            &organization_id.to_string(),
            json!({
                "old_owner": user.id, "new_owner": form.user_id
            }),
        )
        .await
    })
    .await?;
    Ok(Redirect::to("/organizations").status(303))
}

#[derive(Serialize, Clone, Copy)]
#[serde(rename_all = "snake_case")]
enum Plan {
    Starter,
    Growth,
    Enterprise,
}

impl Plan {
    const fn parse(key: &str) -> Option<Self> {
        match key.as_bytes() {
            b"starter" => Some(Self::Starter),
            b"growth" => Some(Self::Growth),
            b"enterprise" => Some(Self::Enterprise),
            _ => None,
        }
    }

    const fn capacity(self, meter: Meter) -> i64 {
        match (self, meter) {
            (Self::Starter, Meter::Members) => 5,
            (Self::Growth, Meter::Members) => 25,
            (Self::Enterprise, Meter::Members) => 250,
            (Self::Starter, Meter::Customers) => 250,
            (Self::Growth, Meter::Customers) => 25_000,
            (Self::Enterprise, Meter::Customers) => 1_000_000,
            (Self::Starter, Meter::Documents) => 100,
            (Self::Growth, Meter::Documents) => 5_000,
            (Self::Enterprise, Meter::Documents) => 100_000,
            (Self::Starter, Meter::DocumentBytes) => 512 * 1024 * 1024,
            (Self::Growth, Meter::DocumentBytes) => 20 * 1024 * 1024 * 1024,
            (Self::Enterprise, Meter::DocumentBytes) => 250 * 1024 * 1024 * 1024,
        }
    }
}

#[laravel::query]
struct PlatformFilters {
    page: Option<u64>,
    q: Option<String>,
}

#[laravel::input]
#[validate(authenticated)]
struct PlatformSettings {
    #[validate(required, max_length(32))]
    plan_key: String,
    #[validate(required, max_length(16))]
    subscription_state: String,
    suspended: bool,
    #[validate(max_length(64))]
    period_ends_at: Option<String>,
}

async fn platform_index(
    Authenticated(user): Authenticated<User>,
    Query(filters): Query<PlatformFilters>,
) -> laravel::Result<Page> {
    access::require(&user, Scope::global(), "platform.organizations.manage").await?;
    let mut query = writable_organizations();
    if let Some(search) = filters.q.as_deref().filter(|s| !s.trim().is_empty()) {
        let search: String = search.trim().chars().take(80).collect();
        query = query.filter(col("name").contains(&search) | col("slug").contains(&search));
    }
    let total = query.count().await?;
    let per_page = 25_u64;
    let page = filters.page.unwrap_or(1).clamp(1, total.div_ceil(per_page).max(1));
    let organizations = query
        .order_by(col("id").desc())
        .limit(per_page)
        .offset((page - 1) * per_page)
        .get::<Organization>()
        .await?;
    Ok(inertia::render(
        "Starter/PlatformOrganizations",
        props! {
            organizations, total, page, per_page, q => filters.q
        },
    ))
}

async fn platform_update(
    Authenticated(user): Authenticated<User>,
    Params(organization_id): Params<i64>,
    Valid(form): Valid<PlatformSettings>,
) -> laravel::Result<Redirect> {
    access::require(&user, Scope::global(), "platform.organizations.manage").await?;
    let plan = Plan::parse(&form.plan_key).ok_or_else(|| field_error("plan_key", "Select a supported plan."))?;
    if !matches!(form.subscription_state.as_str(), "active" | "trial" | "paused") {
        return Err(field_error(
            "subscription_state",
            "Select a supported subscription state.",
        ));
    }
    let period_ends_at = form
        .period_ends_at
        .as_deref()
        .filter(|s| !s.is_empty())
        .map(str::parse::<Timestamp>)
        .transpose()
        .map_err(|_| field_error("period_ends_at", "Enter an ISO 8601 date and time with a UTC offset."))?;
    if form.subscription_state == "trial" && period_ends_at.is_none() {
        return Err(field_error("period_ends_at", "A trial requires an end date."));
    }

    db::transaction(async |tx| {
        let changed = writable_organizations().filter(col("id").eq(organization_id))
            .update(values! { plan_key: &form.plan_key, subscription_state: &form.subscription_state,
                period_ends_at: period_ends_at, suspended: form.suspended, updated_at: laravel::now() }).await?;
        laravel::abort_unless(changed == 1, 404)?;
        for meter in Meter::ALL {
            db::table("organization_usage").filter(col("organization_id").eq(organization_id) & col("meter").eq(meter.code()))
                .update(values! { capacity: plan.capacity(meter) }).await?;
        }
        audit::record(tx, Scope::global(), user.id, "organization.subscription_updated", "organization", &organization_id.to_string(),
            json!({ "plan": form.plan_key, "subscription_state": form.subscription_state, "suspended": form.suspended })).await
    }).await?;

    Ok(Redirect::to("/platform/organizations").status(303))
}

pub(super) async fn reserve(tx: &mut AnyTransaction<'_>, id: i64, meter: Meter, units: i64) -> laravel::Result<()> {
    laravel::abort_unless(units > 0, 500)?;
    let meter = meter.code();
    let now = laravel::now().timestamp();
    let changed = db::query!(
        tx,
        "UPDATE organization_usage SET used = used + {units} \
        WHERE organization_id = {id} AND meter = {meter} AND capacity - used >= {units} \
        AND EXISTS (SELECT 1 FROM organizations WHERE id = {id} AND NOT suspended \
          AND subscription_state IN ('active', 'trial') AND (period_ends_at IS NULL OR period_ends_at > {now}))"
    )
    .update()
    .await?;
    if changed != 1 {
        return Err(laravel::abort_with(
            409,
            "Organization capacity or subscription prevents adding this resource.",
        ));
    }
    Ok(())
}

pub(super) async fn release(tx: &mut AnyTransaction<'_>, id: i64, meter: Meter, units: i64) -> laravel::Result<()> {
    laravel::abort_unless(units > 0, 500)?;
    let meter = meter.code();
    let changed = db::query!(
        tx,
        "UPDATE organization_usage SET used = used - {units} \
        WHERE organization_id = {id} AND meter = {meter} AND used >= {units}"
    )
    .update()
    .await?;
    laravel::abort_unless(changed == 1, 500)
}
