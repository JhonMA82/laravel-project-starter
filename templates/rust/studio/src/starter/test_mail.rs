//! Test transport for the native mail queue. It is compiled only in debug builds.

use std::path::PathBuf;

use laravel::config::mail::MailerConfig;
use laravel::foundation::ApplicationBuilder;
use laravel::mail::{Email, SentMessage, Transport};
use serde_json::json;
use uuid::Uuid;

struct TestMailbox(PathBuf);

impl Transport for TestMailbox {
    async fn send(&self, email: &Email) -> laravel::Result<SentMessage> {
        let id = Uuid::new_v4().to_string();
        let temporary = self.0.join(format!("{id}.tmp"));
        let path = self.0.join(format!("{id}.json"));
        let contents = serde_json::to_vec(&json!({
            "recipients": email.to().iter().map(|recipient| recipient.email()).collect::<Vec<_>>(),
            "html": email.html(),
            "text": email.text(),
        }))?;
        tokio::fs::write(&temporary, contents).await?;
        tokio::fs::rename(temporary, path).await?;
        Ok(SentMessage::new(id))
    }
}

pub fn register(builder: ApplicationBuilder) -> ApplicationBuilder {
    builder
        .with_config(|config, _| {
            if config.app.env.as_str() == "testing" && std::env::var_os("STARTER_E2E_MAIL_DIR").is_some() {
                config
                    .mail
                    .add_mailer("test-mailbox", MailerConfig::custom("test-mailbox"));
            }
        })
        .with_services(|app| {
            app.mail().extend("test-mailbox", async |app, _| {
                if app.config().app.env.as_str() != "testing" {
                    return Err(laravel::Error::msg("The test mailbox requires APP_ENV=testing."));
                }
                let path = std::env::var_os("STARTER_E2E_MAIL_DIR")
                    .ok_or_else(|| laravel::Error::msg("Set STARTER_E2E_MAIL_DIR for the test mailbox."))?;
                Ok(TestMailbox(PathBuf::from(path)))
            });
        })
}
