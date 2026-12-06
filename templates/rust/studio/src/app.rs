use laravel::foundation::ApplicationBuilder;
use laravel::{Application, inertia, model};
use spatie_health::checks::{DatabaseCheck, LaravelDatabase, UsedDiskSpaceCheck};
use spatie_health::integration::{HealthFactory, service_provider as health_provider};
use spatie_health::{Check, Health};
use spatie_permission::{PermissionConfig, TeamRole, service_provider};
use std::sync::Arc;

use crate::http::middleware::{HandleInertiaRequests, request_context, tenant_scope};
use crate::models::User;
use crate::{routes, starter::account};

laravel::db::migrations!(fn migrations = "database/migrations");

pub fn configure() -> ApplicationBuilder {
    let builder = Application::configure()
        .with_migrations(migrations())
        .with_schema(laravel::db::schema!("database/schema"))
        .with_providers(|providers| {
            providers.add(service_provider::<User, TeamRole>());
            providers.add(
                health_provider(HealthFactory(Arc::new(|| {
                    let mut health = Health::new();
                    health.checks([
                        DatabaseCheck::new(Arc::new(LaravelDatabase)).registered(),
                        UsedDiskSpaceCheck::new()
                            .warn_when_used_space_is_above_percentage(80)
                            .fail_when_used_space_is_above_percentage(95)
                            .registered(),
                    ])?;
                    Ok(health)
                })))
                .without_migrations(),
            );
        })
        .with_commands(|commands, _| {
            commands
                .add::<crate::starter::generators::MakeModule>()
                .add::<crate::starter::generators::MakeResource>()
                .add::<crate::starter::generators::MakeDashboard>()
                .add::<crate::starter::generators::MakePage>();
        })
        .with_config(|config, _| {
            let mut permission = config.get::<PermissionConfig>().cloned().unwrap_or_default();
            permission.teams = true;
            config.set(permission);
            let mut health = config
                .get::<spatie_health::config::HealthConfig>()
                .cloned()
                .unwrap_or_default();
            health.stores = vec![spatie_health::config::StoreConfig::Memory];
            config.set(health);
            let mut endpoints = config
                .get::<spatie_health::web::EndpointOptions>()
                .cloned()
                .unwrap_or_default();
            endpoints.always_send_fresh_results = true;
            config.set(endpoints);
        })
        .with_auth(|auth, _| {
            auth.session::<model::Users<User>>();
        })
        .with_routing(|routing, _| {
            routing
                .web(routes::web::routes)
                .api(routes::api::routes)
                .channels(routes::channels::routes)
                .health("/up");
        })
        .with_middleware(|middleware, _| {
            middleware.web(|web| {
                web.append(inertia::middleware(HandleInertiaRequests))
                    .append(request_context)
                    .append(account::require_active)
                    .append(tenant_scope);
            });
        });
    #[cfg(debug_assertions)]
    let builder = crate::starter::test_mail::register(builder);
    builder
}

pub fn create() -> Application {
    configure().create()
}
