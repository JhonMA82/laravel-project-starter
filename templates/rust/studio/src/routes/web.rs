use laravel::http::middleware::PreventRequestForgery;
use laravel::prelude::*;

pub fn routes(route: &mut Router) {
    route.get("/health", spatie_health::web::simple);
    route.get("/health/results", spatie_health::web::json);
    route.get("/", async || Redirect::to("/dashboard"));
    crate::starter::routes(route);
    route
        .fallback(async || laravel::abort(404))
        .without_middleware::<PreventRequestForgery>();
}
