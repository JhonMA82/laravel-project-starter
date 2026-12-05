# Estructura de Laravel Rust

Fuentes: `laravel/rust` rama `0.x` (esqueleto oficial 0.2.0, generado el 2026-12-04) y el árbol oficial 0.2.0 (commit `1f0686d53a8ee50dceb6c6f858cf2a3d5909cd40`) usado por el starter.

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

- Starter: `laravel-rust = "=0.2.0"`, `Cargo.lock` incluido.
- Esqueleto oficial actual: `laravel-rust = "0.2"`; el starter usa 0.2.0 en ambos templates.
- La migración a 0.2.0 exigió el macro de migraciones a nivel de módulo; el resto de APIs compiló sin cambios y las pruebas pasaron.

## Verificación

- `cargo check --locked` y `cargo test --locked` pasan en una app Studio Admin generada con SQLite.
- `npm ci`, `npm run types:check` y `npm run build` pasan.
- `cargo run -- starter:make-resource` es la vía nativa de `make:resource` en Rust; el generador anterior dejó de distribuirse.
