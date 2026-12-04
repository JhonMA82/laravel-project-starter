use laravel::auth::Authenticate;
use laravel::broadcast::{self, Channels};
use laravel::db::{self, AnyRow, Builder, FromRow, col, values};
use laravel::inertia::{self, Page, props};
use laravel::mail::{Address, Message};
use laravel::notification::{self, ReceivesMail};
use laravel::prelude::*;
use laravel::queue::{Queueable, job};
use laravel::schedule::{self, Schedule};
use laravel::time::Timestamp;
use serde::Serialize;
use serde_json::json;
use uuid::Uuid;

use crate::models::User;
use crate::starter::tenancy::{self, Scope};

const TABLE: &str = "starter_notifications";
const PREFERENCES: &str = "starter_notification_preferences";

#[derive(Serialize)]
struct Notice {
    id: String,
    title: String,
    body: String,
    read_at: Option<Timestamp>,
    created_at: Timestamp,
}

impl FromRow for Notice {
    fn from_row(row: &AnyRow) -> laravel::Result<Self> {
        Ok(Self {
            id: row.try_get("id")?,
            title: row.try_get("title")?,
            body: row.try_get("body")?,
            read_at: row.try_get("read_at")?,
            created_at: row.try_get("created_at")?,
        })
    }
}

#[laravel::input]
#[validate(authenticated)]
struct PreferencesForm {
    email_enabled: bool,
}

pub fn routes(route: &mut Router) {
    route.middleware(Authenticate).group(|route| {
        route.get("/notifications", index);
        route.post("/notifications/read-all", mark_all_read);
        route.post("/notifications/{id}/read", mark_read);
        route.put("/notifications/preferences", preferences);
    });
}

pub fn channels(channel: &mut Channels) {
    channel.private("notifications.{scope_id}.{recipient_id}", can_subscribe);
}

async fn can_subscribe(Params((scope_id, recipient_id)): Params<(i64, i64)>, user: Authenticated<User>) -> bool {
    user.id == recipient_id && tenancy::authorize_stored(&user, scope_id).await.is_ok()
}

fn inbox(recipient_id: i64, scope: Scope) -> Builder {
    scope.query(TABLE).filter(col("recipient_id").eq(recipient_id))
}

pub async fn unread_count(recipient_id: i64, scope: Scope) -> laravel::Result<u64> {
    inbox(recipient_id, scope)
        .filter(col("read_at").is_null())
        .count()
        .await
}

async fn index(user: Authenticated<User>, session: Session) -> laravel::Result<Page> {
    let scope = tenancy::authorize(&user, &session).await?;
    let notifications = inbox(user.id, scope)
        .latest("created_at")
        .limit(50)
        .get::<Notice>()
        .await?;
    let email_enabled = email_enabled(user.id).await?;
    let notification_channel = format!("notifications.{}.{}", scope.key(), user.id);
    Ok(inertia::render(
        "Starter/Notifications",
        props! { notifications, email_enabled, notification_channel },
    ))
}

async fn mark_all_read(user: Authenticated<User>, session: Session) -> laravel::Result<Redirect> {
    let scope = tenancy::authorize(&user, &session).await?;
    inbox(user.id, scope)
        .filter(col("read_at").is_null())
        .update(values! { "read_at": laravel::now().timestamp() })
        .await?;
    Ok(Redirect::to("/notifications"))
}

async fn mark_read(
    user: Authenticated<User>,
    session: Session,
    Params(id): Params<String>,
) -> laravel::Result<Redirect> {
    let scope = tenancy::authorize(&user, &session).await?;
    let query = inbox(user.id, scope).filter(col("id").eq(id));
    if !query.exists().await? {
        return Err(laravel::abort(404));
    }
    query
        .filter(col("read_at").is_null())
        .update(values! { "read_at": laravel::now().timestamp() })
        .await?;
    Ok(Redirect::to("/notifications"))
}

async fn preferences(user: Authenticated<User>, Valid(form): Valid<PreferencesForm>) -> laravel::Result<Redirect> {
    db::table(PREFERENCES)
        .upsert(
            values! { "user_id": user.id, "email_enabled": form.email_enabled },
            ["user_id"],
            ["email_enabled"],
        )
        .await?;
    Ok(Redirect::to("/notifications").with("status", "Notification preferences saved."))
}

async fn email_enabled(user_id: i64) -> laravel::Result<bool> {
    Ok(db::table(PREFERENCES)
        .filter(col("user_id").eq(user_id))
        .select(["email_enabled"])
        .first::<bool>()
        .await?
        .unwrap_or(false))
}

pub async fn enqueue(
    recipient_id: i64,
    scope_id: i64,
    event_key: String,
    title: String,
    body: String,
) -> laravel::Result<()> {
    let Some(recipient) = User::find(recipient_id).await? else {
        return Ok(());
    };
    match tenancy::authorize_stored(&recipient, scope_id).await {
        Ok(_) => {}
        Err(error) if error.status() == 403 => return Ok(()),
        Err(error) => return Err(error),
    }
    let id = Uuid::new_v4().to_string();
    let inserted = db::table(TABLE)
        .insert_or_ignore(values! {
            "id": &id,
            "recipient_id": recipient_id,
            "scope_id": scope_id,
            "event_key": event_key,
            "title": title,
            "body": body,
            "created_at": laravel::now().timestamp(),
        })
        .await?;
    if inserted == 1 {
        db::after_commit(move || async move {
            dispatch(scope_id, id).await;
            Ok(())
        })
        .await?;
    }
    Ok(())
}

async fn dispatch(scope_id: i64, id: String) {
    if let Err(error) = (DeliverNotification { scope_id, id }).dispatch().await {
        tracing::warn!(%error, scope_id, "The scheduler will retry the pending notification");
    }
}

#[derive(Queueable)]
pub struct DeliverNotification {
    scope_id: i64,
    id: String,
}

#[job(name = "starter.notifications.deliver", tries = 3, backoff = [5.seconds(), 30.seconds()])]
impl DeliverNotification {
    async fn handle(self) -> laravel::Result<()> {
        let query = db::table(TABLE)
            .filter(col("scope_id").eq(self.scope_id))
            .filter(col("id").eq(&self.id))
            .filter(col("delivered_at").is_null());
        let now = laravel::now();
        let claimed = query
            .clone()
            .filter(col("lease_until").is_null() | col("lease_until").lt(now.timestamp()))
            .update(values! { "lease_until": now.plus(2.minutes()).timestamp() })
            .await?;
        if claimed != 1 {
            return Ok(());
        }
        let result = self.deliver(&query).await;
        let delivered_at = result.as_ref().ok().map(|_| laravel::now().timestamp());
        query
            .update(values! {
                "lease_until": None::<Timestamp>,
                "delivered_at": delivered_at,
            })
            .await?;
        result
    }
}

impl DeliverNotification {
    async fn deliver(&self, query: &Builder) -> laravel::Result<()> {
        let (recipient_id, title, body, mail_sent_at) = query
            .clone()
            .select(["recipient_id", "title", "body", "mail_sent_at"])
            .first::<(i64, String, String, Option<Timestamp>)>()
            .await?
            .or_abort(404)?;
        let Some(user) = User::find(recipient_id).await? else {
            return Ok(());
        };
        if tenancy::authorize_stored(&user, self.scope_id).await.is_err() {
            return Ok(());
        }
        if mail_sent_at.is_none() && email_enabled(user.id).await? {
            notification::to(&EmailRecipient {
                email: user.email,
                name: user.name,
            })
            .send(ActivityEmail { title, body })
            .await?;
            query
                .update(values! { "mail_sent_at": laravel::now().timestamp() })
                .await?;
        }
        if laravel::config().broadcasting.default == "reverb" {
            broadcast::private(format!("notifications.{}.{}", self.scope_id, recipient_id))
                .send_now("notifications.updated", json!({}))
                .await?;
        }
        Ok(())
    }
}

struct EmailRecipient {
    email: String,
    name: String,
}

impl ReceivesMail for EmailRecipient {
    fn mail_address(&self) -> Option<Address> {
        Some(Address::new(&self.email).with_name(&self.name))
    }
}

struct ActivityEmail {
    title: String,
    body: String,
}

#[laravel::notification]
impl ActivityEmail {
    fn mail(&self, _user: &EmailRecipient) -> Message {
        Message::new().subject(self.title.clone()).text(self.body.clone())
    }
}

#[schedule::tasks]
fn notification_schedule(schedule: &mut Schedule) {
    schedule
        .call(recover_pending)
        .name("starter.notifications.recover")
        .every_minute()
        .without_overlapping();
}

async fn recover_pending() -> laravel::Result<()> {
    let items = db::table(TABLE)
        .filter(col("delivered_at").is_null())
        .filter(col("lease_until").is_null() | col("lease_until").lt(laravel::now().timestamp()))
        .oldest("created_at")
        .select(["scope_id", "id"])
        .limit(100)
        .get::<(i64, String)>()
        .await?;
    for (scope_id, id) in items {
        dispatch(scope_id, id).await;
    }
    Ok(())
}
