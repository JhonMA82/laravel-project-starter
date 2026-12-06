use laravel::Application;
use laravel::foundation::ApplicationBuilder;

/// Create a fresh application for tests, reading `.env.testing` or `.env` with the overrides below.
pub fn create() -> Application {
    configure().create()
}

pub fn configure() -> ApplicationBuilder {
    // SQLx 0.9 cannot build an in-memory SQLite URL on Windows (`InvalidPort`).
    // A per-process database file is portable and keeps test runs isolated.
    let testing_db = std::env::var("STARTER_TEST_DATABASE_URL").unwrap_or_else(|_| {
        let path = std::path::Path::new(env!("CARGO_MANIFEST_DIR"))
            .join(format!("testing-{}.sqlite", std::process::id()))
            .to_string_lossy()
            .replace('\\', "/");
        format!("sqlite://{path}?mode=rwc")
    });
    let driver = if testing_db.starts_with("sqlite:") {
        "sqlite"
    } else if testing_db.starts_with("mysql:") || testing_db.starts_with("mariadb:") {
        "mysql"
    } else {
        "postgres"
    };
    crate::configure()
        .for_testing(env!("CARGO_MANIFEST_DIR"))
        .with_envs([
            ("APP_ENV", "testing"),
            ("APP_KEY", "base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="),
            ("DB_CONNECTION", driver),
            ("DATABASE_URL", testing_db.as_str()),
            ("APP_DEBUG", "true"),
            ("BCRYPT_ROUNDS", "4"),
            ("BROADCAST_CONNECTION", "discard"),
            ("CACHE_STORE", "memory"),
            ("FEATURE_STORE", "memory"),
            ("HEALTH_SECRET_TOKEN", "test-health-token"),
            ("HEALTH_ALWAYS_SEND_FRESH_RESULTS", "true"),
            ("INERTIA_SSR", "false"),
            ("MAIL_MAILER", "log"),
            ("OTEL_SDK_DISABLED", "true"),
            ("QUEUE_CONNECTION", "sync"),
            ("SEARCH_ENGINE", "database"),
            ("SESSION_DRIVER", "memory"),
            ("SMS_SENDER", "log"),
            ("WORKFLOW_STORE", "memory"),
        ])
        .refresh_database()
}
