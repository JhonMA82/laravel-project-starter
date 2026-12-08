# Cambios

## Sin publicar

- Estabilización v1: corregido `clippy::needless_question_mark` en el inventario de Rust Studio; el gate PostgreSQL ahora rechaza `CREATEDB`, propiedad de base/esquema/tabla, `CREATE` en esquema, `FORCE RLS` ausente, políticas esperadas ausentes, privilegios extra/PUBLIC y tablas tenant esperadas ausentes, con pruebas negativas reales.
- Inventario S3 homologado: `unowned` y `missing` bloquean la activación; el archivo debe certificar `complete`, vigencia y prefijo, y en PostgreSQL/MySQL las claves se recuentan con la conexión migrator para que RLS no oculte filas. Los comandos nativos de ambos backends y `scripts/s3-inventory.sh` emiten el contrato completo.
- CI de estabilización: matriz de 24 combinaciones por backend/perfil/base, job `postgres-security` con PostgreSQL real, `studio-verify` en aceptación para Go/Rust Studio y dev-loop Go/Rust en Ubuntu/Windows/macOS con puerto ocupado, cierre normal y navegador instrumentado.
- `lps dev` fija `SERVER_PORT`/`SERVER_HOST`, no solo `PORT`, para que la URL de readiness, Vite y el backend coincidan cuando el puerto está ocupado.
- Enterprise PostgreSQL: los tests Go de webhooks abren la transacción tenant (`tenant.WithDBTenant`); el gate exige las tablas de webhooks según el backend. Rust solo implementa webhooks entrantes firmados: `webhooks` queda `partial` y la entrega saliente pendiente de decisión del propietario. El worker Rust compila en `target/queue` y Windows cierra con `.lps/dev.stop`.
- CI final del candidato `1a9c2a1`: verificación **29/29** y aceptación **26/26**, incluidas 24/24 combinaciones, `postgres-security`, S3Mock, Studio Go/Rust y dev-loop Go/Rust en Ubuntu/Windows/macOS.
- Arch primario: G15 ejecutado con ENOSPC real de extracción y journal, corte de red real por proxy y crash/reconciliación de servicio gestionado (Docker CLI con Podman rootless); G17 actualizó un binario candidato `0.1.0` a `0.2.0` desde un bundle firmado de prueba y rechazó manifiesto alterado, release sin firma, clave ajena, hash incorrecto y downgrade sin dañar el ejecutable. v1.0 aceptada para Arch por decisión del propietario; sin release ni tag.

- Cierre correctivo 1.0: `.env.example` sin secretos, `APP_KEY` y credenciales de base de datos únicas por proyecto, planes/JSON sin valores sensibles y utilidad de redacción.
- Eliminación total de Python operativo: mantenimiento upstream portado a Go (`lps upstream ...`), servidores E2E en Node ESM, generadores Rust nativos (`starter:make-*`) y gate `lps legacy-check` en CI.
- Instalación integral desde `lps new`: dependencias, servicios, migraciones, administrador, build, verificación y arranque opcional; estado reanudable en `.lps/install.json`; `setup --json` emite un único resultado final.
- Environment Manager selectivo: `lps doctor --backend` solo exige el toolchain elegido; `doctor --fix` instala Go/Rust con verificación de checksum y consentimiento; `--dry-run` no muta.
- Servicios: SQLite real, PostgreSQL/MySQL mediante servidor existente o contenedor aislado con credenciales únicas, journal y readiness; job de CI PostgreSQL.
- Laravel Rust 0.2.0 en ambos templates; locks regenerados con todos los drivers.
- Go: registro configurable, verificación de email, recuperación de contraseña y API `/api/v1` autenticada por token con rate limit y OpenAPI.
- Frontend Studio compartido en `templates/_shared/studio` con overlays Go/Rust y prueba de composición.
- `lps update` instala releases verificadas con checksums y reemplazo atómico; `lps upstream check` queda separado del framework.
- `lps capabilities add` para habilitar capacidades homologadas en una aplicación Studio Admin existente, con plan revisable, preflight contra ediciones concurrentes, soporte Go/Rust y migración forward-only de tenancy para Rust.
- `lps profiles list` y el modo global `--non-interactive`.
- `lps setup` ofrece iniciar y abrir la aplicación tras una configuración correcta; `--no-start` suprime la pregunta y `lps dev` sigue esperando `/up` antes de abrir el navegador.
- Subsistema `upstream` con manifiesto, lock, comparación de tres vías, comandos no interactivos,
  pruebas con fixtures y workflows de monitorización/verificación.
- CI: normalización LF con `.gitattributes` y formato del overlay Studio corregido.
- Componentes empresariales separados por responsabilidad, con barrel de compatibilidad.
- Localización EN/ES de shell, autenticación, preferencias, dashboard, usuarios, roles y
  organizaciones; formato regional de fechas y números.
- Catorce Agent Skills propias ampliadas y skill `upstream-maintenance` para el generador.
- Prueba E2E de aislamiento de Customer por id directo.
- Localización EN/ES de las superficies estáticas restantes y de las páginas de recurso generadas.
- Demo OMP Supplier fuera del repositorio con workspace, contactos, documentos y acción de estado.

## 0.1.0

- Laravel Rust 0.1.4, Inertia 3 y Studio Admin MIT.
- Perfiles Admin, SaaS y Enterprise y CLI autónoma.
- Cuenta, RBAC, auditoría, organizaciones, documentos, notificaciones, aprobaciones y exportaciones.
- Customers opcional, galería Studio y guías para agentes.

Consulta el alcance y las integraciones pendientes en [verificación](docs/verification/README.md).
