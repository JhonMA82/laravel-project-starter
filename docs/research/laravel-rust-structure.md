# Estructura de Laravel Rust

Fuentes: `laravel/rust` rama `0.x` (esqueleto oficial 0.2.0, generado el 2026-12-04) y el commit fijado `af5a71e6cc376e17101377af2498388d3012c1b6` usado por el starter (0.1.4).

## Esqueleto oficial

```text
src/main.rs              entry point
src/lib.rs               crate app
src/app.rs               ApplicationBuilder, rutas, middleware, driver
src/routes/              web.rs, api.rs, channels.rs
src/http/handlers/       handlers
src/http/middleware/     HandleInertiaRequests
src/models/              modelos
src/config/              configuración
src/console/             comandos
src/events/ listeners/   eventos
database/migrations/     migraciones .rs
resources/views/app.html vista raíz
resources/js/pages/      páginas Inertia
tests/                   pruebas
```

- La librería se llama `app`; las importaciones propias empiezan por `app::`.
- `Cargo.toml` fija `laravel-rust` y sus features de base de datos.
- `src/app.rs` configura migraciones, auth de sesión, rutas, middleware y health check.
- La vista raíz usa funciones Rust (`vite_react_refresh`, `page.component`, `inertia_head`, `inertia`).
- El starter añade `src/starter/*` (5.443 líneas), migraciones `0002_*`, Studio Admin y skills.

## Versiones

- Starter: `laravel-rust = "=0.1.4"`, `Cargo.lock` incluido.
- Esqueleto oficial actual: `laravel-rust = "0.2"`; se usó para comparar, no para migrar este release.
- La migración a 0.2.0 requiere revisar APIs, lock, migraciones y pruebas; está fuera de este release y registrada como limitación.

## Verificación

- `cargo check --locked` y `cargo test --locked` pasan en una app Studio Admin generada con SQLite.
- `npm ci`, `npm run types:check` y `npm run build` pasan.
- El generador Python existente sigue siendo la vía de `make:resource` en Rust; no se usa para crear la aplicación desde `lps`.
