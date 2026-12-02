# Resultados de ejecución

Entorno Linux, Rust 1.99.0, Node 24.22.3, npm 11.19.1, Python 3.12 y Chrome Headless Shell 159.0.8154.6. PostgreSQL 18.7 corrió en una instancia descartable. SQLite usó una base nueva por ejecución de navegador.

| Ejecución | Resultado |
| --- | --- |
| CLI oficial `laravel new ras-official-baseline --rust` | Generación y compilación correctas. Portada, salud y versión por HTTP |
| Base Rust `cargo fmt --check`, `cargo clippy --locked --all-targets -- -D warnings` y `cargo test --locked` | Formato y Clippy correctos. 7 pruebas unitarias y 2 de integración aprobadas |
| Frontend base | Instalación limpia, TypeScript y lint sin errores, build con manifiesto |
| Navegador y SQLite | 12 escenarios aprobados con 14 migraciones, servidor y worker reales |
| Navegador y PostgreSQL | Los mismos 12 escenarios aprobados con 14 migraciones |
| Admin autónomo sin Customers | `tools/verify_generated.py` completó formato, lint, compilación, pruebas Rust, migraciones y 9 escenarios de navegador |
| SaaS generado para PostgreSQL | `cargo fmt --check` y `cargo check --locked --all-targets` correctos con tenancy habilitada |
| Enterprise movido fuera de la raíz | 15 migraciones con Supplier, 11 pruebas Rust y 8 de navegador. Se generaron el módulo, el CRUD y el dashboard con la CLI del proyecto movido |
| Enterprise sin tenancy con galería | TypeScript y build correctos en la aplicación generada. El overlay pasó el lint con los componentes Studio adaptados |
| Cargo Audit 0.23.0 | 473 dependencias, cero vulnerabilidades y cero avisos informativos. Base RustSec `8b46c1ad6c00f8bf237b4b12a64652364eb3b2e8` |
| npm audit de base y galería | Cero vulnerabilidades en ambos lockfiles |

Los escenarios de navegador incluyeron acceso anónimo, invitación administrativa, registro de usuario, verificación de correo, recuperación de contraseña, permisos y desactivación, credenciales externas, CRUD, búsqueda, aislamiento, archivo privado, notificación persistente, exportación y aprobación durable. Las capturas cubren las tres resoluciones y ambos temas. Los resultados de los contenedores y los sistemas operativos adicionales dependen de ejecutar sus jobs configurados en CI.

Reproduce la verificación de generación y autonomía con este comando.

```sh
python tools/verify_generated.py --profile admin --database sqlite --no-customers --browser
```

Usa `--profile enterprise --examples` para la variante con Studio y `STARTER_E2E_DATABASE_URL` para pruebas contra un PostgreSQL descartable. Consulta la [matriz de aceptación](README.md) para los alcances pendientes.
