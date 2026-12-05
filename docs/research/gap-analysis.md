# Brechas del starter oficial

La clasificación describe el origen de cada capacidad. El cierre de una brecha requiere una implementación y una prueba ejecutada.

| Capacidad | Clasificación | Brecha y verificación |
| --- | --- | --- |
| Routing, respuesta Inertia, middleware CSRF, cookies y sesiones | Nativa del framework | Conservar el registro oficial. Comprobar páginas, redirecciones, errores de formularios y sesión por HTTP. |
| Modelo User, migraciones base, bootstrap de Inertia y Agent Skills | Reutilizada de upstream | Partir del skeleton oficial. Conservar el manifiesto de procedencia y verificar las migraciones desde cero. |
| Login, registro, recuperación, verificación y gestión de cuenta | Implementada por el starter sobre APIs nativas | El skeleton expone la portada y ninguna de estas rutas. Incorporar vistas y handlers con auth de sesión, hashing, verificación y broker de contraseñas oficiales. |
| Componentes, tokens, layouts y catálogo | Adaptada de upstream | Retirar la infraestructura Next/TanStack Start. Mantener atribuciones y verificar resolución de componentes, teclado y temas en navegador. |
| Tablas, gráficas y primitives | Proporcionada mediante una dependencia externa | Verificar las versiones transitivas en el lockfile. La búsqueda, ordenamiento, filtros y paginación operan en el servidor. |
| RBAC, organizaciones, membresías y límites | Implementada por el starter | Las policies son nativas. Las relaciones persistidas y el alcance de organización son del producto. Verificar cambios de rol, revocación y aislamiento. Organizaciones y planes carecen de aplicación en Admin. |
| Permisos de Spatie | Adoptado en ambos backends | Go v0.1.3 y Rust v0.1.3 resuelven con Laravel Rust 0.2.0; el RBAC propio de Rust fue reemplazado por las tablas, migración y registrar del paquete. |
| Auditoría | Implementada por el starter | Registrar las mutaciones de dominio con el actor y alcance correspondientes. Verificar redacción de datos y escritura atómica. |
| Documentos | Nativa del framework e implementada por el starter | Storage aporta drivers local y S3. Los metadatos, permisos y asociación de recursos requieren un módulo. |
| Eventos, notificaciones, jobs, workflows y broadcasting | Nativa del framework | Incorporar casos de negocio que ejerciten persistencia, idempotencia, fallos y recuperación. Aprobaciones e integraciones son propias de Enterprise. |
| API para clientes externos | Implementada por el starter sobre routing nativo | Mantener contratos versionados y autorización de alcance sin delegar decisiones al frontend. |
| Generador de aplicación y recursos | Implementada por el starter | El generador oficial produce la base Laravel Rust. El starter aporta perfiles y generación coordinada de backend, frontend y pruebas. |
| Customers | Implementada por el starter | Módulo opcional que demuestra la composición de servicios transversales. Verificar generación con y sin el módulo. |
| Cobros de un proveedor | Integración opcional | Los planes y límites locales requieren persistencia propia. Toda integración de pagos se verifica contra el entorno de pruebas del proveedor. |


## Brechas de la transformación universal (4 de diciembre de 2026)

| Capacidad | Go | Rust | Decisión |
| --- | --- | --- | --- |
| Creación de aplicaciones | `lps new` + plantilla embebida | `lps new` + plantilla embebida | Implementado y verificado |
| Clean | esqueleto oficial 0.2.0 | esqueleto oficial 0.2.0 | Implementado |
| Studio Admin Admin | cuenta, usuarios, roles, auditoría, documentos, notificaciones, preferencias, tokens | completo | Go verificado; Rust verificado |
| Studio Admin SaaS | organizaciones/membresías/invitaciones + scoping | completo | Go verificado en SQLite con pruebas negativas |
| Studio Admin Enterprise | aprobaciones, export CSV por job, webhooks entrantes y salientes firmados | completo | Go verificado en SQLite; reintentos vía cola |
| Generadores nativos | `make-page`, `make-resource`, `make-module` y `make-dashboard` | generador Python existente | Go verificado; generador nativo de Rust pendiente |
| Adición de capacidades | `lps capabilities add` con plan, preflight y rollback | idem | Implementado y verificado; transición de perfil Studio (Clean se rechaza) |
| Spatie Permission | paquete v0.1.3 adoptado | paquete v0.1.3 con rango compatible | Go y Rust verificados con tests de roles/permisos |
| Spatie Activitylog/Media Library/Query Builder | paquetes declaran Go 0.1.0 | rangos compatibles | No adoptado; requiere prueba de compilación |
| Multi-plataforma | Linux amd64 verificado | Linux amd64 verificado | Windows/macOS pendientes de CI |
| MySQL | driver y migraciones sin servidor | idem | No verificado |
