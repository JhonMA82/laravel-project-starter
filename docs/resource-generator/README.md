# Generar recursos administrativos

El generador es un comando nativo de la aplicación Rust (`starter:make-resource`). No
necesita Python, Go ni acceso al repositorio del starter. Ejecútalo desde la raíz de
la aplicación en Windows, macOS o Linux.

## Generar un recurso

```bash
cargo run -- starter:make-resource Supplier \
  --module procurement \
  --fields "name:string,email:email?,status:enum(active|inactive)" \
  --audit --dry-run
cargo run -- starter:make-resource Supplier \
  --module procurement \
  --fields "name:string,email:email?,status:enum(active|inactive)" \
  --audit
cargo run -- migrate
cargo test --test generated_procurement_suppliers
```

`--dry-run` enumera los archivos y actualizaciones del registro sin escribir. Cada
recurso añade un modelo nativo, una migración forward, un contrato TypeScript y una
prueba de esquema y autorización. El descriptor Rust enlaza rutas, permisos,
validación, navegación y las páginas Inertia compartidas. El recurso anterior estará
en `/procurement/suppliers` con permisos `procurement.suppliers.read`, `.create`,
`.update`, `.delete` y `.export`.

`--tenant` exige la feature `tenancy`; sin ella la generación falla antes de escribir.
`--audit` registra las mutaciones del recurso. `--no-tests` omite la prueba generada.
Las relaciones usan `relation(tabla)` y exigen que la tabla de destino se haya
generado antes.

## Tipos

`string`, `text`, `email`, `int`, `decimal`, `bool`, `date`, `datetime`, `uuid`,
`enum(a|b)`, `json` y `relation(tabla)`. Añade `?` al tipo para un campo opcional,
por ejemplo `email:email?`.

## Módulos y dashboards

```bash
cargo run -- starter:make-module inventory
cargo run -- starter:make-dashboard procurement-metrics --resources procurement.suppliers --title "Compras"
cargo run -- starter:make-page reports --title "Informes"
```

El dashboard se abre en `/dashboards/procurement-metrics` y usa conteos reales de los
recursos que el usuario puede consultar en su ámbito activo. La página se abre en
`/reports/reports`.

Los módulos, recursos, dashboards y páginas se registran en
`tools/starter-catalog.json`. No edites `src/starter/generated/mod.rs` a mano: el
generador lo mantiene y detecta un índice desincronizado.

## Diagnóstico y verificación

```bash
cargo fmt --check
cargo clippy --locked --all-targets -- -D warnings
cargo test --locked
npm run types:check
npm run build
npm run test:e2e
```

`tools/e2e-server.mjs` arranca la aplicación y el worker con una base SQLite
descartable y claves aleatorias; no usa Python.
