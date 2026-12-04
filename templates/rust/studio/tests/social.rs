use laravel::auth::MustVerifyEmail;
use laravel::auth::social::{self, Provider, User as SocialUser};
use laravel::db::{self, col};
use laravel::hash;
use laravel::model::create;
use laravel::testing::prelude::*;

use app::models::User;

#[laravel::test]
async fn a_verified_provider_profile_creates_and_logs_in_a_user(app: Application) {
    let social = social::fake().with(
        Provider::GITHUB,
        SocialUser::fake("gh-1001")
            .name("Ada Lovelace")
            .verified_email("ada@example.test"),
    );
    app.get("/auth/github")
        .await
        .assert_redirect_to("https://social.fake/github/authorize");
    let callback = app.get("/auth/github/callback").await;
    callback.assert_redirect_to("/dashboard");
    app.get("/dashboard").with_cookies_from(&callback).await.assert_ok();

    let user = User::query()
        .filter(User::email.eq("ada@example.test"))
        .first()
        .await
        .unwrap()
        .unwrap();
    assert_eq!(user.name, "Ada Lovelace");
    assert!(user.has_verified_email());
    let identity: Option<String> = db::table("social_identities")
        .filter(col("user_id").eq(user.id))
        .value::<String>("provider")
        .await
        .unwrap();
    assert_eq!(identity.as_deref(), Some("github"));
    social.assert_redirected(Provider::GITHUB);
}

#[laravel::test]
async fn linking_a_verified_provider_rotates_an_unverified_account_password(app: Application) {
    let password = hash::make("attacker-password").await.unwrap();
    let existing = create!(User {
        name: "Victim",
        email: "victim@example.test",
        password: &password
    })
    .await
    .unwrap();
    assert!(!existing.has_verified_email());
    let _social = social::fake().with(
        Provider::GITHUB,
        SocialUser::fake("gh-2002").verified_email("victim@example.test"),
    );

    app.get("/auth/github/callback").await.assert_redirect_to("/dashboard");

    let linked = User::find(existing.id).await.unwrap().unwrap();
    assert!(linked.has_verified_email());
    assert!(!hash::check("attacker-password", linked.password.as_str()).await);
    assert!(linked.remember_token.is_none());
    app.post("/login")
        .form(json!({ "email": "victim@example.test", "password": "attacker-password" }))
        .await
        .assert_invalid(&["email"]);
}
