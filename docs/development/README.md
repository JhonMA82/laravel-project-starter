# Desarrollo y actualizaciones

Genera un módulo y un recurso desde la aplicación. Usa la página genérica para altas y listados y un detalle propio cuando las relaciones lo requieran. Customers muestra relaciones, auditoría y adjuntos. Tras editar el esquema ejecuta `cargo run --locked -- migrate`, `cargo test --locked` y `npm run types:check`.

Para actualizar Laravel Rust compara la crate y su commit publicado. Actualiza el pin y Cargo.lock. Genera cada perfil, verifica bases nuevas y migraciones sobre datos existentes en PostgreSQL y SQLite. Contrasta cambios de contratos con el [inventario de upstream](../research/upstream-audit.md).
