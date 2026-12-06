use laravel::foundation::ApplicationBuilder;
use laravel::{Application, inertia, model};
use spatie_permission::{PermissionConfig, TeamRole, service_provider};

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
