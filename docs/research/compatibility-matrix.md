# Matriz de compatibilidad

Corte: 2026-12-06. La fuente ejecutable es `catalog/compatibility.yaml`; esta tabla explica la evidencia.

| Backend | Plantilla | Perfil | SQLite | PostgreSQL | MySQL | Evidencia |
| --- | --- | --- | --- | --- | --- | --- |
| Laravel Go 0.2.0 | clean | clean | verificado | **verificado** | **verificado** | SQLite: esqueleto oficial, `go build ./...`, `go test ./...`. PostgreSQL 17.12 local (2026-12-06): `lps new` + `lps verify`, tests en `lps_pg_go_clean_test_1` (9 tablas). MySQL 8.0.33 (CI 47601555796): tests en `app_go_clean_test_1` |
| Laravel Go 0.2.0 | studio-admin | admin | **verificado** | **verificado** | **verificado** | SQLite y PostgreSQL: CI 47597016872, Playwright 7/7 en PostgreSQL local. MySQL 8.0.33 (CI 47601555796): instalación y `lps verify`; tests en `app_test_1`; índice Spatie acortado |
| Laravel Go 0.2.0 | studio-admin | saas | **verificado** | **verificado** | **verificado** | SQLite y PostgreSQL: CI 47597016872, RLS con rol no propietario. MySQL 8.0.33 (CI 47601555796): instalación, `lps verify` y tests de tenancy en `app_saas_test_1` |
| Laravel Go 0.2.0 | studio-admin | enterprise | **verificado** | **verificado** | **verificado** | SQLite y MySQL: aprobaciones, export CSV por job, webhooks firmados con replay. PostgreSQL 17.12 local (2026-12-06): `lps new` + `lps verify`, tests en `lps_pg_go_enterprise_test_1` (27 tablas) y HTTP 200; RLS en documentos, notificaciones, aprobaciones, exportaciones y tablas de webhooks, con `starter_api_tokens` de alcance de aplicación |
| Laravel Rust 0.2.0 | clean | clean | verificado | **verificado** | **verificado** | SQLite: `cargo check`, `cargo test`. PostgreSQL 17.12 local (2026-12-06): `lps new` + `lps verify`, tests en `lps_pg_rust_clean_1` (10 tablas). MySQL 8.0.33 (CI 47601555796): `app_rust_clean_1` |
| Laravel Rust 0.2.0 | studio-admin | admin, saas | **verificado** | **verificado** | **verificado** | SQLite y PostgreSQL: `cargo fmt/clippy/test --locked`; CI 47597016872 en PostgreSQL. RLS PostgreSQL 17.12 (2026-12-06): migración `0008`, middleware `tenant_scope` y test negativo con rol no propietario. MySQL 8.0.33 local: `lps new` + `lps verify` para admin y saas; tests en slots `app_rust_studio*_test_1` (31-35 tablas) y HTTP 200 |
| Laravel Rust 0.2.0 | studio-admin | enterprise | **verificado** | **verificado** | **verificado** | PostgreSQL 17.12 local (2026-12-06): `lps new` + `lps verify`, tests en `lps_pg_rust_enterprise_test_1/2` (34 tablas) y HTTP 200; RLS con migración `0008` y `tenant_scope`. SQLite verificado; MySQL local con migraciones enterprise y tests en `app_rust_studio_enterprise_test_1` |

## Reglas

- `verified`: una ejecución real dejó evidencia en este árbol.
- `unverified`: el código existe pero no se ejecutó la combinación; `lps new` exige `--allow-unverified` y avisa.
- `in-progress`: falta una pieza funcional; `lps new` exige `--allow-unverified` y avisa.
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

# PostgreSQL (CI 47597016872 y local 17.12)
LPS_DATABASE_URL=postgres://... lps new demo --backend go|rust --database postgres ...
STARTER_TEST_DATABASE_URL=postgres://.../app_test lps verify --target /tmp/demo
go test ./tests/feature -run TestPostgresRowLevelSecurityIsolatesTenantTables

# MySQL (local 8.0.33; go clean|studio-admin, rust clean|studio-admin)
LPS_DATABASE_URL=mysql://root:root@127.0.0.1:3307/app lps new demo \
  --backend go|rust --template clean|studio-admin --database mysql ...
STARTER_TEST_DATABASE_URL=mysql://root:root@127.0.0.1:3307/app_test lps verify --target /tmp/demo
go test ./...        # Go tests use app_*_test_1
cargo test --locked  # Rust tests use app_*_test_1 slots

# Rust clean y Studio
lps new demo --backend rust --template clean|studio-admin ...
cargo check --locked
cargo test --locked
npm ci && npm run types:check && npm run build
```

## No verificado

- Las 24 combinaciones backend/perfil/base están verificadas con ejecución real (SQLite, PostgreSQL 17.12 local y MySQL 8.0.33 local/CI). Siguen fuera de esta matriz: RLS PostgreSQL en Rust y en las tablas enterprise de Go (los filtros de aplicación siguen activos), la instalación release en Windows/macOS y el aprovisionamiento Docker real.
- MySQL/MariaDB: Go Studio (admin, saas, enterprise), Go clean, Rust clean y Rust Studio (admin, saas, enterprise) verificados en MySQL 8.0.33 local. El SQL PostgreSQL crudo de Rust Studio se sustituyó por el query builder portable; la matriz de CI MySQL incluye los tres perfiles de Rust Studio.
- Windows/macOS: el CI ejecuta los comandos de catálogo en ubuntu/macos/windows; las instalaciones release siguen pendientes.
- Navegador real: Playwright se ejecutó en local (Go y Rust, SQLite; Go también en PostgreSQL); las capturas viven fuera del árbol.
