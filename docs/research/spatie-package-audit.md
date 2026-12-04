# Auditoría de paquetes Spatie para Laravel Go y Rust

Corte: 2026-12-04. Fuentes: GitHub API de `spatie/*`, `README.md`, `go.mod` y `Cargo.toml` de cada repositorio. Todos los paquetes encontrados declaran licencia MIT.

## Paquetes publicados

| Paquete | Go | Rust | Compatibilidad declarada | Adoptado |
| --- | --- | --- | --- | --- |
| Permission | `v0.1.3` | `v0.1.3` | Go exige `go.laravel.com v0.2.0`; Rust `>=0.1.0,<1.0` | No |
| Activitylog | `v0.1.2` | `v0.2.2` | Go exige `go.laravel.com v0.1.0`; Rust `>=0.1.0,<1.0` | No |
| Media Library | `v0.1.1` | `v0.1.6` | Go exige `go.laravel.com v0.1.0`; Rust `>=0.1.0,<1.0` | No |
| Query Builder | `v0.1.0` | `v0.1.1` | Go exige `go.laravel.com v0.1.0`; Rust `>=0.1.0,<1.0` | No |
| Health | `v0.1.2` | `v0.1.4` | Go exige `go.laravel.com v0.2.0`; Rust `>=0.1.0,<1.0` | No |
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
2. El starter conserva su RBAC, auditoría y documentos propios porque ya tienen migraciones, UI, autorización y pruebas verdes en este release.
3. Adoptar un paquete exige un cambio de esquema, migración de datos, adaptación de handlers y una prueba negativa de aislamiento. No se hace a la vez que la transformación universal.
4. Los primeros candidatos son **Permission Go** y **Health Go** (declaran `go.laravel.com v0.2.0`) y **Permission Rust** (rango compatible). Activitylog, Media Library y Query Builder Go declaran `go.laravel.com v0.1.0`, anterior al esqueleto actual; requieren una prueba de compilación antes de prometerlos.
5. Webhooks, backup, PDF y Stripe quedan fuera hasta que una aplicación real necesite esa capacidad y se verifiquen firmas, reintentos e idempotencia.

## Evidencia reproducible

```sh
gh api repos/spatie/laravel-permission-go/releases/latest --jq .tag_name
curl -sL https://raw.githubusercontent.com/spatie/laravel-permission-go/main/go.mod
curl -sL https://raw.githubusercontent.com/spatie/laravel-permission-rust/main/Cargo.toml
```

Los enlaces y versiones se actualizan en `catalog/capabilities.yaml` y en la matriz de compatibilidad cuando se adopte un paquete.
