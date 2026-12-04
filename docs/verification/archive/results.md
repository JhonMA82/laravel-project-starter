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
| Consolidación 2026-12-02 — subsistema upstream | 55 tests unitarios verdes; status/check/plan/sync dry-run/report ejecutados |
| Consolidación 2026-12-02 — CI overlay | Aplicación enterprise con galería: `vp check` 360 archivos, typecheck y build correctos |
| Consolidación 2026-12-02 — CRLF | Clon simulado con `core.autocrlf=true` conserva LF gracias a `.gitattributes`; árbol CRLF reproduce el fallo de CI |
| Consolidación 2026-12-02 — i18n y componentes | `vp check` base 98 archivos; shell/auth/preferencias/dashboard/usuarios/roles/organizaciones EN/ES |
| Consolidación 2026-12-02 — generación integrada | Admin/SQLite sin Customers: fmt, clippy, 10 pruebas Rust, build, npm check/types/build y módulo/dashboard generados |
| Consolidación 2026-12-02 — E2E | Admin/SQLite: 10/10 Playwright (incluye i18n); SaaS + Customers/SQLite: 14/14, incluidos i18n, cambio de organización y aislamiento cruzado de Customer |
| Consolidación 2026-12-02 — GitHub Actions | Run `46823024585` sobre `e9f7159`: 8/8 jobs verdes (Linux, macOS, Windows, SaaS, dependencias, upstream, contenedor) |
| Consolidación 2026-12-02 — i18n final | 273 claves `t()` sin faltantes; 99 archivos formateados, 85 sin errores; build verde |
| Consolidación 2026-12-02 — OMP Supplier | `cargo test --locked` verde; Playwright supplier workspace 1/1 (organización, supplier, contacto, PDF, suspensión) |
| Integraciones 2026-12-02 — OAuth | Fake del framework: 2/2 pruebas Rust (alta y vinculación con rotación de credenciales), callback autenticado y UI social 1/1 |
| Integraciones 2026-12-02 — 2FA por correo | OTP de un solo uso: E2E 1/1 con código erróneo y código válido; redirección a verificación de correo respetada |
| Integraciones 2026-12-02 — S3-compatible | Playwright 1/1: carga autenticada, worker, descarga privada con sesión y rechazo anónimo contra Moto |
| Integraciones 2026-12-02 — broadcast | Playwright 1/1: Soketi/Pusher, canal privado y notificación sin recarga |
| Commit `8e6a80b` — pruebas y E2E | Rust 11/11; admin 7/7 + 3 omitidas por política; SaaS+Customers 11/11 + 3 omitidas por política; `npm run check` 102 archivos |

Los escenarios de navegador incluyeron acceso anónimo, invitación administrativa, registro de usuario, verificación de correo, recuperación de contraseña, permisos y desactivación, credenciales externas, CRUD, búsqueda, aislamiento, archivo privado, notificación persistente, exportación y aprobación durable. Las capturas cubren las tres resoluciones y ambos temas. Los resultados de los contenedores y los sistemas operativos adicionales dependen de ejecutar sus jobs configurados en CI.

Reproduce la verificación de generación y autonomía con este comando.

```sh
python tools/verify_generated.py --profile admin --database sqlite --no-customers --browser
```

Usa `--profile enterprise --examples` para la variante con Studio y `STARTER_E2E_DATABASE_URL` para pruebas contra un PostgreSQL descartable. Consulta la [matriz de aceptación](README.md) para los alcances pendientes.
