# Auditoría de Laravel Rust

Corte de auditoría del 1 de diciembre de 2026, zona America/Matamoros. El lanzamiento del framework es beta y Laravel advierte que las versiones anteriores a 1.0 pueden cambiar APIs y configuración.

## Repositorios y versiones observados

| Proyecto | Evidencia | Función |
| --- | --- | --- |
| [laravel/rust](https://github.com/laravel/rust/tree/af5a71e6cc376e17101377af2498388d3012c1b6) | Rama `0.x`, commit `af5a71e6cc376e17101377af2498388d3012c1b6`, MIT | Esqueleto React oficial que se inspeccionó como fuente de la base |
| [laravel/rust-framework](https://github.com/laravel/rust-framework) | Rama `0.x`, HEAD de auditoría `3693a2dc291f2c0508ca3209cac50f0087fa7f05`, MIT | Código fuente y guías del framework |
| [laravel-rust 0.1.4](https://crates.io/crates/laravel-rust/0.1.4) | `Cargo.lock` del resultado oficial. El archivo `.cargo_vcs_info.json` del paquete registra `1bd3cdf1129c093b0c19042d5a5ebd4f16b4a610`. SHA-256 `720eb3a3e71c72853c23465cfdd6f479f707efaa06df2cc2b9d43393e6111bca`. | Dependencia de ejecución del esqueleto, exporta el namespace `laravel` |
| [laravel/cli-releases](https://github.com/laravel/cli-releases/releases/tag/v0.3.0) | `Laravel CLI 0.3.0` y artefacto oficial `x86_64-unknown-linux-gnu` | CLI para descargar el esqueleto, instalar frontend y compilar |
| [inertiajs/inertia-laravel-rust](https://github.com/inertiajs/inertia-laravel-rust) | `0.1.1` en el lock de Cargo de la aplicación oficial | Adaptador servidor transitivo del framework |

El commit de publicación de la crate y el HEAD de la rama del framework son estados distintos. La adaptación debe usar las guías que incluye la crate resuelta, y comparar la rama vigente solo para investigar actualizaciones.

## Generación oficial ejecutada

El [instalador](https://laravel.com/install.sh) se descargó, se comprobó su sintaxis con `sh -n` y se ejecutó con `LARAVEL_CLI_UNMANAGED_INSTALL` en un directorio temporal. Se ejecutó `laravel new ras-official-baseline --rust` con Rust 1.99.0, Node 24.22.3, npm 11.19.1 y Git 2.56.1. La CLI devolvió `{"success":true,"name":"ras-official-baseline","directory":"/tmp/ras-official-baseline"}`, dejó un lock de Cargo y creó el entorno de aplicación. Se comprobó que el `src/app.rs` generado coincidía byte por byte con el archivo del commit inspeccionado del esqueleto.

`laravel new --help` agrupa `--using`, `--database`, `--react` y `--no-node` como opciones para PHP. El modo Rust ya genera React con `--rust`. La configuración de perfiles, dependencias y base de datos requiere un overlay propio válido. Un proyecto generado puede arrancar directamente con su binario Cargo sin depender del instalador.

`npm run types:check`, `npm run check` y `npm run build` finalizaron con código cero. El lint nativo comprobó doce archivos por formato y cinco por lint y tipos, y se produjo `public/build/manifest.json`. La compilación Rust que forma parte de la generación oficial terminó. La validación de migración y HTTP se registra aparte.

## Convenciones comprobadas en el código

| Área | Convención | Clasificación |
| --- | --- | --- |
| Aplicación | `src/app.rs` configura `ApplicationBuilder`; el crate de la aplicación se importa como `app` | Reutilizada de upstream |
| Enrutamiento | `src/routes/web.rs`, `src/routes/api.rs` y `src/routes/channels.rs`. El conjunto API se monta con prefijo `/api`. Las mutaciones web se someten al middleware CSRF | Nativa del framework |
| Datos | `#[model]`, columnas tipadas, relaciones, `laravel::db::migrations!`, esquema de migraciones con creación de usuarios, resets, sesiones, caché y jobs | Nativa del framework y reutilizada de upstream |
| Páginas | `laravel::inertia::render` con nombres de página resueltos en `resources/js/pages`, middleware `HandleInertiaRequests` y vista raíz `resources/views/app.html` | Nativa del framework y adaptada de upstream |
| Autenticación | `User` con `Authenticatable`, guard de sesión por `model::Users<User>`, hashes excluidos de la serialización. El esqueleto solo publica bienvenida, estado de salud y versión API | Reutilizada de upstream para identidad y persistencia. Flujos y UI implementados por el starter |
| Formulario y privacidad | `#[laravel::input]`, reglas tipadas, redirecciones de validación web y 422 JSON para API; `Password` y `PasswordHash` no se serializan a props | Nativa del framework |
| Policies | `#[policy]`, `Gate` y métodos del usuario autorizado; las membresías y los permisos persistentes son del dominio | Nativa del framework para ejecución de policies. RBAC implementado por el starter |
| Restablecimiento y correo | Password broker nativo, verificación de correo, rutas marcadas mediante `#[laravel::auth::page(...)]`, transporte configurable y fakes de pruebas oficiales | Nativa del framework. Handlers, pantallas y políticas de registro implementados por el starter |
| OAuth | Social login nativo para GitHub, Google y Microsoft con credenciales externas | Nativa del framework. Integración opcional, sin verificación con proveedores |
| Segundo factor | El esqueleto y las guías de autenticación inspeccionados carecen de un flujo 2FA integrado | Sin implementación nativa comprobada |
| Jobs y workflows | `#[job]`, `Queueable`, `#[workflow]`, persistencia y reanudación, scheduler y workers. Los usos de exportación, documentos, avisos y aprobación son del dominio | Nativa del framework para orquestación. Flujos implementados por el starter |
| Notificaciones | Laravel entrega correo, SMS, Slack y canales de paquete. La bandeja de aplicación, preferencias y estado de lectura requieren persistencia propia | Nativa del framework para entrega. Bandeja implementada por el starter |
| Almacenamiento | Fachada `laravel::storage` con disco privado local o S3 compatible. La autorización y el espacio de nombres por tenant son del dominio | Nativa del framework y complementada por el starter |
| Tiempo real | Broadcasting y autorización de canales privados en `src/routes/channels.rs` | Nativa del framework |
| Pruebas | `#[laravel::test]`, `RefreshDatabase` mediante la configuración de testing y helpers para solicitudes Inertia | Nativa del framework y reutilizada de upstream |
| Agents | El esqueleto incluye siete Agent Skills y el paquete incluye guías Markdown de su versión | Reutilizada de upstream |

[Guía de instalación](https://laravel.com/rust/docs/installation) · [Documentación fuente del framework](https://github.com/laravel/rust-framework/tree/0.x/docs) · [Anuncio de la beta](https://laravel.com/blog/introducing-laravel-for-rust)
