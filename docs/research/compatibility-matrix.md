# Matriz de compatibilidad

Corte: 2026-12-06. La fuente ejecutable es `catalog/compatibility.yaml`; esta tabla explica la evidencia.

| Backend | Plantilla | Perfil | SQLite | PostgreSQL | MySQL | Evidencia |
| --- | --- | --- | --- | --- | --- | --- |
| Laravel Go 0.2.0 | clean | clean | verificado | no verificado | no verificado | Esqueleto oficial, `go build ./...`, `go test ./...` |
| Laravel Go 0.2.0 | studio-admin | admin | **verificado** | **verificado** | no soportado | SQLite: `go build`, `go test`, HTTP login/dashboard/users/audit/documents/tokens. PostgreSQL: CI 47597016872 migró, compiló y probó; Playwright 7/7 en PostgreSQL 18.7 local |
| Laravel Go 0.2.0 | studio-admin | saas | **verificado** | **verificado** | no soportado | SQLite: `go build`, `go test`, aislamiento de documentos/auditoría, HTTP organizaciones. PostgreSQL: CI 47597016872; instalación y `lps verify` locales; RLS con rol no propietario (falla al desactivarla) |
| Laravel Go 0.2.0 | studio-admin | enterprise | **verificado** | no verificado | no soportado | SQLite: aprobaciones, export CSV por job, webhooks firmados con replay y aislamiento negativo. PostgreSQL: pendiente |
| Laravel Rust 0.2.0 | clean | clean | verificado | no verificado | no verificado | `cargo check`, `cargo test` (0.2.0) |
| Laravel Rust 0.2.0 | studio-admin | admin, saas | **verificado** | **verificado** | no verificado | SQLite y PostgreSQL: `cargo fmt/clippy/test --locked`, `npm ci`, `npm run types:check`, `npm run build`; CI 47597016872 en PostgreSQL. Tenancy de aplicación, sin RLS |
| Laravel Rust 0.2.0 | studio-admin | enterprise | **verificado** | no verificado | no verificado | SQLite verificado; PostgreSQL pendiente. Tenancy de aplicación, sin RLS |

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

# Rust clean y Studio
lps new demo --backend rust --template clean|studio-admin ...
cargo check --locked
cargo test --locked
npm ci && npm run types:check && npm run build
```

## No verificado

- PostgreSQL enterprise (Go y Rust) y PostgreSQL clean: no se ejecutaron en este corte.
- MySQL/MariaDB: no hay servidor disponible.
- Windows/macOS: el CI ejecuta los comandos de catálogo en ubuntu/macos/windows; las instalaciones release siguen pendientes.
- Navegador real: Playwright se ejecutó en local (Go y Rust, SQLite; Go también en PostgreSQL); las capturas viven fuera del árbol.
