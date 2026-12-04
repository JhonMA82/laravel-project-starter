# Estructura de Laravel Go

Fuente: documentación oficial `https://laravel.com/go/docs/0.x`, módulo `go.laravel.com v0.2.0`, esqueleto generado con Laravel CLI 0.5.0 el 2026-12-04.

## Esqueleto oficial

```text
main.go                    laravel.Run(bootstrap.Options())
bootstrap/app.go           rutas, middleware, driver, migraciones, servicios
routes/web.go api.go channels.go
handlers/<feature>/        handlers por recurso
models/user.go             struct + table
database/migrations/       migraciones Go
database/seeders/          seeders
database/factories/        factories
resources/views/app.html   vista raíz de Inertia
resources/js/pages/        componentes Inertia
resources/js/app.tsx       entrada de Inertia
resources/resources.go     embed de vistas
tests/                     pruebas feature
commands/                  comandos de consola
jobs/ events/ listeners/   colas y eventos
services/                  servicios compartidos
```

- El módulo siempre se llama `app`; las importaciones propias empiezan por `app/`.
- `bootstrap.Options` es la única configuración; un paquete se activa listándolo en `Packages`.
- Las rutas API se montan bajo `/api`; `/up` es el health check.
- Inertia se activa con `inertia.Middleware{Share: ..., ErrorPage: "Error"}` en el grupo web.
- La autenticación de sesión se añade con `auth.Session[models.User]{}` después de `StartSession`.
- Las migraciones son funciones registradas en `migrations.All`; `schema.Create`/`schema.Alter` construyen el esquema.
- Las pruebas usan `laraveltest.New(t, bootstrap.Options(), laraveltest.RefreshDatabase)`.
- La base por defecto es PostgreSQL; SQLite/MySQL se seleccionan cambiando el driver en `bootstrap/app.go` y `DATABASE_URL`.

## Lo que el starter añade

- `starter/` con cuenta, acceso, auditoría, documentos, notificaciones, preferencias y tokens.
- `models/starter.go` con `TableName()` para tablas `permissions`, `starter_*` y `audit_events`.
- Una migración `0002_01_01_000000_create_starter_tables` que altera `users` y crea las tablas.
- `starter.Share` para el prop `_starter` que consume el AppShell.
- Pruebas feature de autenticación, autorización negativa y Admin.

## Diferencias con Laravel Rust

| Aspecto | Go | Rust |
| --- | --- | --- |
| Paquetes | paquetes Go en la raíz del módulo | módulos bajo `src/` |
| Registro | `bootstrap.Options` + `Packages` | `ApplicationBuilder` + features de Cargo |
| Migraciones | funciones Go en `database/migrations` | funciones Rust con `laravel::db::migrations!` |
| Driver | import + `db.Driver` en `bootstrap/app.go` | feature `database-*` en `Cargo.toml` |
| Vistas | `resources/views/app.html` con funciones Go | `resources/views/app.html` con funciones Rust |
| Pruebas | `laraveltest.Client` | `#[laravel::test]` y helpers Rust |

No se impone la estructura de un backend al otro.
