# Matriz de compatibilidad

Corte: 2026-12-04. La fuente ejecutable es `catalog/compatibility.yaml`; esta tabla explica la evidencia.

| Backend | Plantilla | Perfil | SQLite | PostgreSQL | MySQL | Evidencia |
| --- | --- | --- | --- | --- | --- | --- |
| Laravel Go 0.2.0 | clean | clean | verificado | no verificado | no verificado | Esqueleto oficial, `go build ./...`, `go test ./...` |
| Laravel Go 0.2.0 | studio-admin | admin | **verificado** | no verificado | no soportado | `go build`, `go test`, HTTP login/dashboard/users/audit/documents/tokens, `npm run types:check`, `npm run build` |
| Laravel Go 0.2.0 | studio-admin | saas | **verificado** | no verificado | no soportado | `go build`, `go test`, tests de aislamiento de documentos/auditoría, HTTP crear/cambiar organización, settings e invitación; `npm run types:check`, `npm run build` |
| Laravel Go 0.2.0 | studio-admin | enterprise | **verificado** | no verificado | no soportado | `go build`, `go test`, aprobaciones, export CSV por job, webhooks entrantes/salientes firmados con replay y aislamiento negativo; `npm run types:check`, `npm run build` |
| Laravel Rust 0.2.0 | clean | clean | verificado | no verificado | no verificado | `cargo check`, `cargo test` (0.2.0) |
| Laravel Rust 0.2.0 | studio-admin | admin, saas, enterprise | **verificado** | no verificado | no verificado | `cargo check --locked`, `cargo test --locked`, `npm ci`, `npm run types:check`, `npm run build` |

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

# Rust clean y Studio
lps new demo --backend rust --template clean|studio-admin ...
cargo check --locked
cargo test --locked
npm ci && npm run types:check && npm run build
```

## No verificado

- PostgreSQL: hay servidor 18 instalado, pero la ejecución final de migraciones y páginas sobre PostgreSQL no se completó en este corte.
- MySQL/MariaDB: no hay servidor disponible.
- Windows/macOS: no hay runner en este entorno; el CI es la vía.
- Navegador real: las capturas visuales solo cuentan si Chromium se ejecutó; en caso contrario el informe lo dice.
