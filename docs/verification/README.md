# Informe de entrega y verificación

Corte del 1 de diciembre de 2026 en México. La versión de trabajo es 0.1.0.

## Implementación

Laravel Rust 0.1.4 gobierna rutas, sesiones, policies, consultas, migraciones, colas, almacenamiento y workflows. Inertia conecta React y TypeScript estricto con handlers del monolito. La base visual adapta Studio Admin Next MIT. La galería opcional porta 30 vistas de ejemplo a Vite más Inertia. Las aplicaciones emitidas incluyen herramientas locales y lockfiles.

| Fuente integrada | Versión o revisión |
| --- | --- |
| Skeleton Laravel Rust | `af5a71e6cc376e17101377af2498388d3012c1b6` |
| Laravel Rust | `0.1.4`, revisión publicada `1bd3cdf1129c093b0c19042d5a5ebd4f16b4a610` |
| Generador oficial | Laravel CLI 0.3.0 |
| Studio Admin Next MIT | `57dba9d48237ea104a929942b98fbe9a199e6cdc`, versión 2.2.0 |
| Studio Admin TanStack, comparativa | `868b59e5bab6beec29c7a5841261099250cd5604` |
| Inertia | React/Vite 3.8.0, servidor 0.1.1 |
| Frontend | React 19.3.0, Vite Plus 1.8.0, Tailwind 4.3.3 y TypeScript 5.9.3 |
| Navegador | Playwright 1.65.2 y Chrome Headless Shell 159.0.8154.6 |

[Inventario de pantallas](../research/studio-admin-inventory.md) · [Dependencias](../research/dependency-matrix.md) · [Procedencia y avisos](../research/upstream-provenance.md)

## Evidencia principal

- La CLI oficial generó y compiló una aplicación Rust con React. El servidor respondió HTTP 200 en `/`, `/up` y `/api/version`. La ruta de versión devolvió 0.1.4.
- En Linux, el starter compiló con Rust 1.99.0. Se ejecutaron rustfmt, Clippy con warnings como errores, pruebas Rust, comprobación TypeScript, lint y build.
- Playwright comprobó autenticación, recuperación, correo y permisos, CRUD, aislamiento, almacenamiento privado, notificaciones, worker, aprobación durable y exportación. El buzón efímero sustituyó al proveedor externo, mientras el framework renderizó el correo y ejecutó su cola.
- La aplicación Enterprise se generó fuera de la raíz, se movió, recibió su propio repositorio Git y generó Procurement, Supplier y su dashboard usando la CLI incluida. Compiló y ejecutó migraciones, pruebas de autorización y CRUD en navegador.
- El frontend opcional pasó TypeScript, formato, lint y compilación en la aplicación generada. La cobertura visual del shell incluye escritorio, tablet y móvil, teclado, tema claro y oscuro, y desborde.
- Las auditorías de npm en la base y la galería reportaron cero vulnerabilidades. Se retiró la dependencia gráfica de la portada de ejemplo y sus dependencias vulnerables. Cargo Audit reportó cero vulnerabilidades y cero avisos informativos en el lock final.

## Matriz de aceptación

| Criterio | Estado y evidencia |
| --- | --- |
| Framework real, ORM, migraciones y sesión | Verificado contra el scaffolding oficial y la aplicación del starter. Las rutas web usan Inertia y React |
| Studio, temas, layouts y galería | Adaptación ejecutable. Build y typecheck de la superposición y capturas del shell |
| Autenticación, registro, recuperación, correo verificado y revocación | Verificado con requests reales y buzón de test. OAuth verificado con fake del framework; 2FA por correo verificado en navegador |
| Usuarios y RBAC | Invitación, creación de rol, grant, rechazo, lectura autorizada y cierre de sesión por desactivación probados |
| Organizaciones y aislamiento | Creación, cambio de organización y rechazo a lectura y archivo de otra organización probados. Invitaciones y planes persistidos. Cobertura exhaustiva de cada regla de cuota pendiente |
| Auditoría | Eventos aplicados persistidos y consultados en navegador. Unitarias para redacción y CSV |
| Documentos | Carga local, procesamiento por worker, descarga autorizada y rechazo de descarga cruzada verificados. Flujo S3 verificado contra un endpoint S3-compatible local |
| Notificaciones | Creación y marcado de lectura verificados. Entrega en tiempo real verificada con Soketi/Pusher y página de notificaciones sin recarga |
| Configuración | Perfil, región y preferencias guardan datos en el servidor. Tema, teclado y tamaños verificados en navegador. Localización EN/ES en shell, autenticación, preferencias, dashboard, usuarios, roles y organizaciones; etiquetas dinámicas de recursos pendientes |
| Colas, exportación y aprobación | Workflow nativo y CSV generados por un worker verificados. Pruebas exhaustivas de recuperación tras fallos pendientes |
| API externa | Ruta versionada, credenciales emitidas y revocadas, y lectura autorizada probadas. Recepción HMAC implementada. Integraciones webhook de terceros pendientes |
| Planes y suscripciones | Estados y límites locales en SaaS. Cobro comercial y pasarela externos fuera de esta implementación |
| Generación | Estructura común, perfiles, esquema declarativo validado y CRUD generado. Prueba de autonomía ejecutada |
| Módulo Customers | CRUD, filtros, auditoría, dashboard y aislamiento ejercitados. Contactos y adjuntos específicos tienen implementación. Falta cobertura E2E individual de todas sus operaciones |
| Agent Skills | Siete oficiales conservadas; catorce skills propias ampliadas con comandos, convenciones y aceptación. Skill `upstream-maintenance` exclusiva del generador. Demostración OMP pendiente |
| CI, contenedores y operación | CI multiperfil, Dockerfile, Compose, workers y guía de despliegue. Fallo de overlay corregido y verificado localmente; re-ejecución Windows/macOS y Docker pendientes |
| Seguridad y deps | Pruebas negativas de permisos, aislamiento, archivos y credenciales; nueva prueba E2E de lectura cruzada por id. Auditorías de locks. Matriz integral en infraestructura de destino pendiente |
| Documentación y licencias | Guías en español, licencias de upstream, inventario y registro de decisiones |

La aceptación integral de la versión queda pendiente. Los [resultados reproducibles](results.md) indican las ejecuciones completadas. Las [capturas](captures/) provienen de la suite de navegador.

## Consolidación 2026-12-02

- [Informe de consolidación](consolidation-2026-12-02.md) — evidencia, matriz y límites.
- [Informe final](final-report-2026-12-02.md) — respuesta al encargo.
- [Demo OMP Supplier](omp-supplier-demo.md) — aplicación fuera del repositorio y evidencia E2E.
- [Integraciones OAuth, 2FA, S3 y broadcast](integrations-2026-12-02.md) — evidencia reproducible y límites.
