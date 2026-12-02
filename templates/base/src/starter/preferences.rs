use laravel::auth::Authenticated;
use laravel::config::Section;
use laravel::db::{self, col, values};
use laravel::inertia::{self, Page, props};
use laravel::prelude::*;
use laravel::validation::{InvalidInput, Valid};
use serde::Serialize;

use crate::models::User;

#[derive(Clone, Section)]
struct Defaults {
    #[env("STARTER_THEME", default = "system")]
    theme: String,
    #[env("STARTER_LOCALE", default = "en")]
    locale: String,
    #[env("STARTER_TIMEZONE", default = "UTC")]
    timezone: String,
}

#[derive(db::FromRow, Serialize)]
pub struct Appearance {
    pub theme: String,
    pub locale: String,
    pub timezone: String,
}

pub async fn current(user_id: i64) -> laravel::Result<Appearance> {
    let saved = db::table("starter_preferences")
        .filter(col("user_id").eq(user_id))
        .select(["theme", "locale", "timezone"])
        .first::<Appearance>()
        .await?;
    Ok(saved.unwrap_or_else(|| {
        let config = laravel::config();
        let defaults = config.section::<Defaults>();
        Appearance {
            theme: defaults.theme.clone(),
            locale: defaults.locale.clone(),
            timezone: defaults.timezone.clone(),
        }
    }))
}

pub fn routes(route: &mut Router) {
    route.get("/settings/appearance", show);
    route.patch("/settings/appearance", update);
}

async fn show(user: Authenticated<User>) -> laravel::Result<Page> {
    Ok(inertia::render(
        "Starter/Preferences",
        props! { appearance => current(user.id).await? },
    ))
}

#[laravel::input]
#[validate(anyone)]
struct AppearanceInput {
    #[validate(required, max_length(10))]
    theme: String,
    #[validate(required, max_length(16))]
    locale: String,
    #[validate(required, max_length(64))]
    timezone: String,
}

async fn update(user: Authenticated<User>, Valid(input): Valid<AppearanceInput>) -> laravel::Result<Redirect> {
    let mut errors = InvalidInput::new();
    if !matches!(input.theme.as_str(), "light" | "dark" | "system") {
        errors.add("theme", "Select light, dark, or system.");
    }
    if !matches!(input.locale.as_str(), "en" | "es" | "es-MX") {
        errors.add("locale", "Choose a locale supported by the application.");
    }
    if laravel::time::tz::TimeZone::get(&input.timezone).is_err() {
        errors.add("timezone", "Enter a valid IANA time zone.");
    }
    if !errors.is_empty() {
        return Err(errors.into());
    }
    db::table("starter_preferences")
        .upsert(
            [values! {"user_id": user.id, "theme": &input.theme, "locale": &input.locale, "timezone": &input.timezone}],
            ["user_id"],
            ["theme", "locale", "timezone"],
        )
        .await?;
    Ok(Redirect::to("/settings/appearance"))
}
