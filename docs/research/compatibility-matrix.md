# Matriz de compatibilidad

Corte: 2026-12-06. La fuente ejecutable es `catalog/compatibility.yaml`; esta tabla explica la evidencia.

| Backend | Plantilla | Perfil | SQLite | PostgreSQL | MySQL | Evidencia |
| --- | --- | --- | --- | --- | --- | --- |
| Laravel Go 0.2.0 | clean | clean | verificado | no verificado | **verificado** | SQLite: esqueleto oficial, `go build ./...`, `go test ./...`. MySQL 8.0.33 (CI 47601555796): instalación y `go test` con `app_go_clean_test_1` (10 tablas) |
| Laravel Go 0.2.0 | studio-admin | admin | **verificado** | **verificado** | **verificado** | SQLite y PostgreSQL: CI 47597016872, Playwright 7/7 en PostgreSQL local. MySQL 8.0.33 (CI 47601555796): instalación y `lps verify`; tests en `app_test_1`; índice Spatie acortado |
| Laravel Go 0.2.0 | studio-admin | saas | **verificado** | **verificado** | **verificado** | SQLite y PostgreSQL: CI 47597016872, RLS con rol no propietario. MySQL 8.0.33 (CI 47601555796): instalación, `lps verify` y tests de tenancy en `app_saas_test_1` |
| Laravel Go 0.2.0 | studio-admin | enterprise | **verificado** | no verificado | **verificado** | SQLite: aprobaciones, export CSV por job, webhooks firmados con replay. MySQL 8.0.33 (CI 47601555796): instalación y `lps verify`; tests en `app_enterprise_test_1`. PostgreSQL: pendiente |
| Laravel Rust 0.2.0 | clean | clean | verificado | no verificado | **verificado** | SQLite: `cargo check`, `cargo test`. MySQL 8.0.33 (CI 47601555796): instalación y `cargo test` con `app_rust_clean_1` (10 tablas) |
| Laravel Rust 0.2.0 | studio-admin | admin, saas | **verificado** | **verificado** | en progreso | SQLite y PostgreSQL: `cargo fmt/clippy/test --locked`; CI 47597016872 en PostgreSQL. MySQL bloqueado: SQL Postgres (`ON CONFLICT`/`RETURNING`) en `access.rs`, `customers.rs` y `resources.rs` |
| Laravel Rust 0.2.0 | studio-admin | enterprise | **verificado** | no verificado | en progreso | SQLite verificado; PostgreSQL pendiente. MySQL bloqueado por el mismo SQL Postgres embebido |

## Reglas

- `verified`: una ejecución real dejó evidencia en este árbol.
- `unverified`: el código existe pero no se ejecutó la combinación; `lps new` exige `--allow-unverified` y avisa.
- `in-progress`: falta una pieza funcional; la CLI rechaza la combinación.
- `unsupported`: no hay driver/receta; la CLI rechaza la combinación.

## Comandos ejecutados

```sh
# Creador
go build ./...
go test ./...

# Go clean y Go Studio Admin
lps new demo --backend go --template clean|studio-admin ...
lps setup --target /tmp/demo
lps verify --target /tmp/demo
go run . migrate
STARTER_ADMIN_* go run . starter:admin

# PostgreSQL (CI 47597016872 y local 18.7)
LPS_DATABASE_URL=postgres://... lps new demo --backend go|rust --database postgres ...
lps verify --target /tmp/demo
go test ./tests/feature -run TestPostgresRowLevelSecurityIsolatesTenantTables

# MySQL (local 8.0.33; go clean|studio-admin, rust clean)
LPS_DATABASE_URL=mysql://root:root@127.0.0.1:3307/app lps new demo \
  --backend go|rust --template clean|studio-admin --database mysql ...
lps verify --target /tmp/demo
go test ./...        # Go tests use app_*_test_1
cargo test --locked  # Rust clean refreshes app_rust_clean_1

# Rust clean y Studio
lps new demo --backend rust --template clean|studio-admin ...
cargo check --locked
cargo test --locked
npm ci && npm run types:check && npm run build
```

## No verificado

- PostgreSQL enterprise (Go y Rust) y PostgreSQL clean: no se ejecutaron en este corte.
- MySQL/MariaDB: Go Studio (admin, saas, enterprise), Go clean y Rust clean verificados en MySQL 8.0.33 local. Rust Studio Admin queda en progreso porque su SQL embebido usa `ON CONFLICT`/`RETURNING` de PostgreSQL.
- Windows/macOS: el CI ejecuta los comandos de catálogo en ubuntu/macos/windows; las instalaciones release siguen pendientes.
- Navegador real: Playwright se ejecutó en local (Go y Rust, SQLite; Go también en PostgreSQL); las capturas viven fuera del árbol.
