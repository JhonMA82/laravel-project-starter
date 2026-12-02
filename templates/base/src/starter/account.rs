use laravel::auth::{Auth, Authenticate, EmailVerification, MustVerifyEmail, Passwords, RedirectIfAuthenticated};
use laravel::config::Section;
use laravel::console::{Console, command};
use laravel::hash::Password;
use laravel::http::{Next, middleware, middleware::Throttle};
use laravel::inertia::{self, Inertia, Page, props};
use laravel::model::{create, update};
use laravel::prelude::*;
use laravel::rate_limit::{self, Limit};
use laravel::validation::{InvalidInput, ValidRequest};

use crate::models::User;
use crate::starter::access;

#[derive(Clone, Section)]
pub struct AccountConfiguration {
    #[env("STARTER_REGISTRATION", default = false)]
    registration: bool,
    #[env("STARTER_VERIFY_EMAIL", default = true)]
    verify_email: bool,
}

pub fn routes(route: &mut Router) {
    route.middleware(RedirectIfAuthenticated).group(|route| {
        route.get("/login", show_login);
        route
            .post("/login", login)
            .middleware(Throttle::per_minute(30).bucket("login-ip"));
        route.get("/register", show_register);
        route
            .post("/register", register)
            .middleware(Throttle::per_minute(6).bucket("register"));
        route.get("/forgot-password", show_forgot_password);
        route
            .post("/forgot-password", send_reset_link)
            .middleware(Throttle::per_minute(6).bucket("forgot-password"));
        route.get("/reset-password/{token}", show_reset_password);
        route
            .post("/reset-password", reset_password)
            .middleware(Throttle::per_minute(10).bucket("reset-password"));
    });

    route.middleware(Authenticate).group(|route| {
        route.post("/logout", logout);
        route.get("/verify-email", verification_notice);
        route
            .post("/verify-email", resend_verification)
            .middleware(Throttle::per_minute(6).bucket("verification-resend"));
        route
            .get("/verify-email/{id}/{hash}", verify_email)
            .middleware(Throttle::per_minute(6).bucket("verification-verify"));
        route.get("/settings/account", show_account);
        route.patch("/settings/account", update_account);
        route
            .put("/settings/password", update_password)
            .middleware(Throttle::per_minute(6).bucket("change-password"));
        route
            .delete("/settings/sessions", revoke_other_sessions)
            .middleware(Throttle::per_minute(6).bucket("revoke-sessions"));
    });
}

#[middleware]
pub async fn require_active(
    auth: Auth<User>,
    inertia: Inertia,
    request: Request,
    next: Next,
) -> laravel::Result<Response> {
    if auth.user().await?.is_some_and(|user| !user.active) {
        auth.logout().await?;
        inertia.clear_history();
        return Ok(Redirect::to("/login").into_response());
    }

    Ok(next.run(request).await)
}

#[middleware]
pub async fn require_verified(
    auth: Auth<User>,
    config: Section<AccountConfiguration>,
    request: Request,
    next: Next,
) -> laravel::Result<Response> {
    if config.verify_email && auth.user().await?.is_some_and(|user| !user.has_verified_email()) {
        if request.expects_json() {
            return Err(laravel::abort(403));
        }
        return Ok(Redirect::to("/verify-email").into_response());
    }

    Ok(next.run(request).await)
}

#[laravel::input]
#[validate(anyone)]
pub struct Login {
    #[transform(lowercase)]
    #[validate(required, email, max_length(254))]
    email: String,
    #[validate(required)]
    password: Password,
    #[serde(default)]
    remember: bool,
}

#[laravel::auth::page(login)]
pub async fn show_login(config: Section<AccountConfiguration>) -> Page {
    render("login", props! { registration => config.registration })
}

pub async fn login(
    auth: Auth<User>,
    config: Section<AccountConfiguration>,
    form: ValidRequest<Login>,
) -> laravel::Result<Redirect> {
    let limit = Limit::per_minute(5);
    let key = format!("login:{}:{}", form.request().ip(), form.email);

    rate_limit::check(&key, limit).await??;
    let user = auth.validate(&form.email, &form.password).await?;
    let Some(user) = user.filter(|user| user.active) else {
        rate_limit::hit(&key, limit).await?;
        return Err(InvalidInput::new()
            .with("email", "These credentials do not match our records.")
            .into());
    };

    auth.login(&user).remember(form.remember).await?;
    rate_limit::clear(&key).await?;
    Ok(Redirect::to(if config.verify_email && !user.has_verified_email() {
        "/verify-email"
    } else {
        "/dashboard"
    }))
}

pub async fn logout(auth: Auth<User>, inertia: Inertia) -> laravel::Result<Redirect> {
    auth.logout().await?;
    inertia.clear_history();
    Ok(Redirect::to("/login"))
}

#[laravel::input]
#[validate(anyone)]
pub struct Register {
    #[validate(required, max_length(120))]
    name: String,
    #[transform(lowercase)]
    #[validate(required, email, max_length(254), unique(User::email))]
    email: String,
    #[validate(required, password, confirmed)]
    password: Password,
}

async fn show_register(config: Section<AccountConfiguration>) -> laravel::Result<Page> {
    laravel::abort_unless(config.registration, 404)?;
    Ok(render("register", props! {}))
}

async fn register(
    auth: Auth<User>,
    verification: EmailVerification<User>,
    config: Section<AccountConfiguration>,
    request: Request,
) -> laravel::Result<Redirect> {
    laravel::abort_unless(config.registration, 404)?;
    let form = request.validate::<Register>().await?;
    let user = create!(User {
        name: &form.name,
        email: &form.email,
        password: &form.password
    })
    .await?;
    auth.login(&user).await?;

    if config.verify_email {
        verification.send_link(&user).await?;
        return Ok(Redirect::to("/verify-email"));
    }

    Ok(Redirect::to("/dashboard"))
}

#[laravel::input]
#[validate(anyone)]
pub struct ForgotPassword {
    #[transform(lowercase)]
    #[validate(required, email, max_length(254))]
    email: String,
}

async fn show_forgot_password() -> Page {
    render("forgot", props! {})
}

async fn send_reset_link(passwords: Passwords<User>, Valid(form): Valid<ForgotPassword>) -> laravel::Result<Redirect> {
    passwords.send_reset_link(&form.email).await?;
    Ok(Redirect::back().with("status", "If that address has an account, a reset link has been sent."))
}

#[laravel::input]
#[validate(anyone)]
pub struct ResetPassword {
    #[validate(required, max_length(256))]
    token: String,
    #[transform(lowercase)]
    #[validate(required, email, max_length(254))]
    email: String,
    #[validate(required, password, confirmed)]
    password: Password,
}

#[laravel::query]
pub struct ResetLink {
    #[default]
    email: String,
}

#[laravel::auth::page(reset_password)]
pub async fn show_reset_password(
    passwords: Passwords<User>,
    Params(token): Params<String>,
    Query(ResetLink { email }): Query<ResetLink>,
) -> laravel::Result<Page> {
    if passwords.validate(&email, &token).await?.is_none() {
        return Ok(render("expired", props! {}));
    }

    Ok(render("reset", props! { token, email }))
}

async fn reset_password(passwords: Passwords<User>, Valid(form): Valid<ResetPassword>) -> laravel::Result<Redirect> {
    passwords.reset(&form.email, &form.token, &form.password).await?;
    Ok(redirect!(show_login).with("status", "Your password has been reset."))
}

#[laravel::auth::page(verification_notice)]
pub async fn verification_notice(user: Authenticated<User>) -> Response {
    if user.has_verified_email() {
        return Redirect::to("/dashboard").into_response();
    }

    render("verify", props! { email => &user.email }).into_response()
}

async fn resend_verification(
    user: Authenticated<User>,
    verification: EmailVerification<User>,
) -> laravel::Result<Redirect> {
    verification.send_link(&user).await?;
    Ok(Redirect::back().with("status", "A new verification link has been sent."))
}

#[laravel::auth::page(verify_email)]
pub async fn verify_email(verification: EmailVerification<User>) -> laravel::Result<Redirect> {
    verification.verify().await?;
    Ok(Redirect::to("/dashboard").with("status", "Your email is verified."))
}

async fn show_account(user: Authenticated<User>) -> Page {
    inertia::render("Starter/Account", props! { account => &*user })
}

#[laravel::input]
#[validate(authenticated)]
pub struct UpdateAccount {
    #[validate(required, max_length(120))]
    name: String,
    #[transform(lowercase)]
    #[validate(required, email, max_length(254))]
    email: String,
    #[validate(required, current_password)]
    current_password: Password,
    #[validate(required, max_length(12))]
    locale: String,
    #[validate(required, max_length(64))]
    timezone: String,
}

async fn update_account(
    Authenticated(mut user): Authenticated<User>,
    verification: EmailVerification<User>,
    config: Section<AccountConfiguration>,
    Valid(form): Valid<UpdateAccount>,
) -> laravel::Result<Redirect> {
    if User::query()
        .filter(User::email.eq(&form.email))
        .filter(User::id.ne(user.id))
        .exists()
        .await?
    {
        return Err(InvalidInput::new()
            .with("email", "This email address is already in use.")
            .into());
    }

    let changed_email = user.email != form.email;
    let verified_at = if changed_email { None } else { user.email_verified_at };
    update!(user {
        name: &form.name,
        email: &form.email,
        email_verified_at: verified_at,
        locale: &form.locale,
        timezone: &form.timezone
    })
    .await?;
    if changed_email && config.verify_email {
        verification.send_link(&user).await?;
    }

    Ok(Redirect::back().with("status", "Account updated."))
}

#[laravel::input]
#[validate(authenticated)]
pub struct UpdatePassword {
    #[validate(required, current_password)]
    current_password: Password,
    #[validate(required, password, confirmed)]
    password: Password,
}

async fn update_password(auth: Auth<User>, Valid(form): Valid<UpdatePassword>) -> laravel::Result<Redirect> {
    auth.update_password(&form.password).await?;
    Ok(Redirect::back().with("status", "Password updated."))
}

#[laravel::input]
#[validate(authenticated)]
pub struct RevokeSessions {
    #[validate(required, current_password)]
    password: Password,
}

async fn revoke_other_sessions(auth: Auth<User>, Valid(form): Valid<RevokeSessions>) -> laravel::Result<Redirect> {
    auth.update_password(&form.password).await?;
    Ok(Redirect::back().with("status", "Other sessions signed out."))
}

fn render(mode: &str, mut page_props: inertia::Props) -> Page {
    page_props.insert("mode", mode.to_owned());
    inertia::render("Starter/Auth", page_props)
}

/// Create the initial platform administrator from STARTER_ADMIN_* environment variables.
#[command("starter:admin")]
pub async fn bootstrap_admin(console: &mut Console) -> laravel::Result<()> {
    let name = std::env::var("STARTER_ADMIN_NAME")
        .unwrap_or_default()
        .trim()
        .to_owned();
    let email = std::env::var("STARTER_ADMIN_EMAIL")
        .unwrap_or_default()
        .trim()
        .to_lowercase();
    let password = std::env::var("STARTER_ADMIN_PASSWORD").unwrap_or_default();

    if name.is_empty()
        || name.len() > 120
        || email.len() > 254
        || !email
            .split_once('@')
            .is_some_and(|(local, domain)| !local.is_empty() && domain.contains('.') && !domain.contains('@'))
        || email.chars().any(char::is_whitespace)
        || !(16..=72).contains(&password.len())
    {
        return Err(std::io::Error::other(
            "Set STARTER_ADMIN_NAME, STARTER_ADMIN_EMAIL and a password of 16–72 bytes in STARTER_ADMIN_PASSWORD.",
        )
        .into());
    }

    access::bootstrap(&name, &email, Password::from(password)).await?;
    console.success("Initial platform administrator created.");
    Ok(())
}
