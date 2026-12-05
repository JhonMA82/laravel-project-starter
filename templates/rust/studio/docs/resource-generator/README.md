# Generadores nativos

Los generadores viven dentro de la aplicación Rust y se ejecutan con Cargo. No
necesitan Python, Go ni acceso al repositorio del starter.

```sh
cargo run -- starter:make-module procurement --label Procurement
cargo run -- starter:make-resource Supplier \
  --module procurement \
  --fields "name:string,email:email,status:enum(active|inactive)" \
  --audit
cargo run -- starter:make-dashboard procurement-metrics \
  --resources procurement.suppliers --title "Compras"
cargo run -- starter:make-page reports
```

Tipos admitidos en `--fields`: `string`, `text`, `email`, `int`, `decimal`,
`bool`, `date`, `datetime`, `uuid`, `enum(a|b)`, `json` y `relation(tabla)`.
Añade `?` al tipo para un campo opcional (`email:email?`). El nombre del recurso
es PascalCase; el módulo y los valores de enum son kebab-case.

## Garantías

- `--dry-run` imprime los archivos y actualizaciones sin escribir nada.
- Un lock evita dos generadores concurrentes.
- Los archivos existentes no se sobrescriben; un fallo revierte los archivos
  creados y restaura `src/starter/generated/mod.rs` y `tools/starter-catalog.json`.
- La migración, el descriptor `Resource`, la ruta protegida, los permisos y el
  contrato TypeScript se generan desde la misma especificación.
- `--tenant` exige una aplicación con la feature `tenancy`; `--audit` activa la
  auditoría del recurso; `--no-tests` omite la prueba de aceptación.

Después de generar:

```sh
cargo run -- migrate
cargo test --locked
npm run types:check
```

La navegación se actualiza a partir de los recursos registrados; no edites
`src/starter/generated/mod.rs` a mano.
