# Auditoría de paquetes Spatie para Laravel Go y Rust

Corte: 2026-12-04. Fuentes: GitHub API de `spatie/*`, `README.md`, `go.mod` y `Cargo.toml` de cada repositorio. Todos los paquetes encontrados declaran licencia MIT.

## Paquetes publicados

| Paquete | Go | Rust | Compatibilidad declarada | Adoptado |
| --- | --- | --- | --- | --- |
| Permission | `v0.1.3` | `v0.1.3` | Go exige `go.laravel.com v0.2.0`; Rust `>=0.1.0,<1.0` | **Go y Rust adoptados** |
| Activitylog | `v0.1.2` | `v0.2.2` | Go exige `go.laravel.com v0.1.0`; Rust `>=0.1.0,<1.0` | No |
| Media Library | `v0.1.1` | `v0.1.6` | Go exige `go.laravel.com v0.1.0`; Rust `>=0.1.0,<1.0` | No |
| Query Builder | `v0.1.0` | `v0.1.1` | Go exige `go.laravel.com v0.1.0`; Rust `>=0.1.0,<1.0` | No |
| Health | `v0.1.2` | `v0.1.5` | Go exige `go.laravel.com v0.2.0`; Rust `>=0.1.0,<1.0` | **Go y Rust adoptados** |
| Backup | `v0.1.2` | `v0.1.3` | Sin lock común verificado | No |
| PDF | `v0.1.2` | `v0.1.3` | Sin lock común verificado | No |
| Suspicious Login | `v0.1.1` | `v0.1.2` | Sin lock común verificado | No |
| Webhook Client | `v0.1.1` | `v0.1.3` | Sin lock común verificado | No |
| Webhook Server | `v0.1.1` | `v0.1.2` | Sin lock común verificado | No |
| Schedule Monitor | `v0.1.1` | `v0.1.3` | Sin lock común verificado | No |
| Response Cache | `v0.1.1` | `v0.1.2` | Sin lock común verificado | No |
| CSP | `v0.1.0` | `v0.1.1` | Sin lock común verificado | No |
| Honeypot | `v0.1.1` | `v0.1.2` | Sin lock común verificado | No |
| Stripe Webhooks | `v0.1.1` | `v0.1.2` | Sin lock común verificado | No |
| Simple Excel | no existe (404) | no existe (404) | — | No |
| Mailcoach | no existe (404) | no existe (404) | — | No |

Estrellas observadas: Permission Go/Rust 4/6, Activitylog 2/3, Media Library 2/4, resto 0–5. Todos los repositorios están activos (push del 2026-12-03/04) y ninguno está archivado.

## Decisión de este release

1. Los paquetes existen y son MIT; no se inventó ningún nombre.
2. **Spatie Permission Go v0.1.3 está adoptado**: registra sus tablas, el seed crea `super-admin` (`*`) y `admin`, los handlers de usuarios/roles/permisos usan el registrar y las pruebas cubren CRUD de rol y asignación.
3. **Spatie Permission Rust v0.1.3 está adoptado**: usa la migración del paquete con teams, registra `Registrar<TeamRole>`, reemplaza las tablas `access_*` por el esquema Spatie y las pruebas cubren bootstrap, roles globales, asignación, permisos y borrado; el registrar del paquete confirma los mismos grants.
4. Activitylog, Media Library y Query Builder Go declaran `go.laravel.com v0.1.0`, anterior al esqueleto actual; requieren una prueba de compilación antes de prometerlos.
5. Webhooks, backup, PDF y Stripe quedan fuera hasta que una aplicación real necesite esa capacidad y se verifiquen firmas, reintentos e idempotencia.

## Evidencia reproducible

```sh
gh api repos/spatie/laravel-permission-go/releases/latest --jq .tag_name
curl -sL https://raw.githubusercontent.com/spatie/laravel-permission-go/main/go.mod
curl -sL https://raw.githubusercontent.com/spatie/laravel-permission-rust/main/Cargo.toml
```

Los enlaces y versiones se actualizan en `catalog/capabilities.yaml` y en la matriz de compatibilidad cuando se adopte un paquete.

## Corte 2026-12-06

Se adoptó **Health** en ambos backends con checks reales:

- Go `github.com/spatie/laravel-health-go v0.1.2`: `Database`, `Cache` y
  `UsedDiskSpace` (warn 80, fail 95) registrados en `bootstrap/app.go`. La ruta
  `GET /health` (bare) devuelve `{"healthy":true}` o 503 y exige
  `X-Secret-Token`; el token es aleatorio por proyecto en `.env`
  (`HEALTH_SECRET_TOKEN`). El comando `health:check` queda registrado.
- Rust `spatie-laravel-health v0.1.5`: `Database` (LaravelDatabase) y
  `UsedDiskSpace`, store en memoria, `.without_migrations()`; rutas
  `GET /health` y `GET /health/results`, ambas con el mismo token.
- Pruebas: `TestHealthEndpointRequiresTheTokenAndRunsChecks` (Go) exige 403 sin
  token, 200 con token y 503 al sustituir `Database` por un check fallido.
  `the_health_endpoint_requires_its_token` (Rust) exige 403/200 en SQLite.
- El token se genera en `compose` solo para Studio Admin y aparece como
  `APP_HEALTH_TOKEN` en `.env.example`.

### Matriz de decisión

| Paquete | Go | Rust | Decisión |
| --- | --- | --- | --- |
| Permission | 0.1.3 | 0.1.3 | Adoptado y probado (sin cambios) |
| Health | 0.1.2 | 0.1.5 | **Adoptado y probado** |
| Activitylog | 0.1.2 compila con go.laravel.com 0.2.0 (`go build`, exit 0) | 0.2.3 declara `laravel >=0.1.0,<1.0` | No seleccionado: el audit nativo ya cubre tenant, redacción, correlación y RLS; sustituirlo duplicaría contratos |
| Media Library | 0.1.1 compila con 0.2.0 (tras resolver sus sums) | 0.1.6 declara rango compatible | No seleccionado: `documents` nativo conserva discos privados, autorización, cuotas y aislamiento; las conversiones de imagen no son un requisito |
| Query Builder | 0.1.0 compila con 0.2.0 | 0.1.1 declara rango compatible | No seleccionado: el query builder del framework y `#[laravel::query]`/parámetros tipados ya cubren filtros, orden y paginación |
| Webhooks, Backup, PDF, Schedule Monitor, Response Cache, CSP, Honeypot, Suspicious Login | ports publicados | ports publicados | Pendientes de una necesidad de producto y de una prueba de integración; el starter ya cubre webhooks firmados y CSV |

Criterio para reconsiderar Activitylog, Media Library o Query Builder: que una
aplicación real requiera una capacidad que el sistema nativo no pueda cubrir sin
duplicar contratos, y que una prueba de integración en ambos motores la valide.

### Evidencia reproducible

```sh
# Go: los tres ports compilan contra el framework fijado
cd /tmp/app && go build github.com/spatie/laravel-activitylog-go
go build github.com/spatie/laravel-query-builder-go
go build github.com/spatie/laravel-medialibrary-go

# Health
go test ./tests/feature -run TestHealthEndpointRequiresTheTokenAndRunsChecks -v
cargo test --locked --test health
```

## Decisiones tras la pasada funcional (2026-12-07)

| Paquete | Go | Rust | Decisión | Evidencia / límite |
| --- | --- | --- | --- | --- |
| Permission | 0.1.3 adoptado | 0.1.3 adoptado | Adoptado y verificado | Migraciones, registrar, roles/equipos y pruebas de asignación en ambos backends |
| Health | 0.1.2 adoptado | 0.1.5 adoptado | Adoptado y verificado | Checks Database/Cache/Disk y endpoints con token; 403/200/503 |
| Activitylog | 0.1.2 compila con `go.laravel.com 0.2.0` | 0.2.2 declarado | Evaluado, **no seleccionado** | La auditoría nativa ya incluye tenant, redacción, correlación y RLS; no se duplica la fuente de verdad. Pruebas funcionales de integración del paquete: **NOT RUN**; son requisito si se adopta |
| Media Library | 0.1.1 compila con 0.2.0 | 0.1.6 declarado | Evaluado, **no seleccionado** | Documentos nativos cubren discos privados, autorización y cuotas; integración funcional del paquete: **NOT RUN** |
| Query Builder | 0.1.0 compila con 0.2.0 | 0.1.1 declarado | Evaluado, **no seleccionado** | El query builder del framework y los filtros tipados ya cubren el contrato; integración funcional del paquete: **NOT RUN** |
| Backup, PDF, Schedule Monitor, Response Cache, CSP, Honeypot, Suspicious Login, Webhooks, Stripe | — | — | Pendiente / sin necesidad de producto demostrada | No se añaden dependencias ni pantallas sin un caso de uso; reevaluar con una aplicación real |
| Simple Excel, Mailcoach | 404 | 404 | No existe | No se inventa el paquete |

La regla de adopción sigue siendo upstream-first: una compilación correcta no
basta para adoptar; hacen falta pruebas funcionales representativas, migración
forward-only, registro nativo y ausencia de duplicación. Los paquetes no
seleccionados no se añaden a Clean ni a Studio.
