---
author: Juan
branch: main
status: in-progress
---
# Cierre correctivo v1 — roles PostgreSQL, servicios e instalación

## Intent

La tercera auditoría del HEAD `0d8fb0b` reabre G05–G09 y G15–G16: el
aprovisionamiento PostgreSQL entrega al runtime la identidad bootstrap
(superusuario), el instalador exige Docker aunque ya exista una base externa,
el journal de servicios ignora errores y el ciclo `dev`/cancelación no está
acreditado. Esta feature corrige esos defectos en el código vigente y deja
evidencia ejecutada; no amplía el producto.

## Scope

Incluye:

- PostgreSQL con tres identidades: bootstrap (solo aprovisiona), migrator
  (propietario del esquema) y aplicación (`NOSUPERUSER NOBYPASSRLS`, sin
  propiedad de tablas protegidas).
- DSN externa explícita (`LPS_DATABASE_URL`) sin Docker y sin fallback; DSN
  generada local sin servidor puede aprovisionar un contenedor.
- Verificación con la DSN runtime real: atributos, membresías, RLS y permisos;
  el modo SaaS falla cerrado.
- Journal de servicios atómico, intención antes de efectos, reconciliación sin
  duplicar ni borrar volúmenes, identificador estable por ruta.
- Lock de sistema operativo (sin robo por antigüedad) y contexto cancelable.
- `lps dev` con cancelación durante readiness y limpieza del grupo de procesos.
- Documentación y matriz de aceptación actualizadas con lo ejecutado.

No incluye:

- Publicar una release, etiqueta o credencial.
- Cambiar la arquitectura, la CLI o las 24 combinaciones homologadas.
- Adoptar paquetes Spatie nuevos sin necesidad de producto demostrada.
- Sustituir infraestructura externa no disponible (Docker daemon, runners
  Windows/macOS): se registra `BLOCKED` con el procedimiento ejecutable.

## Checklist

- [x] `Resolve` decide fuente de servicio antes del plan de toolchains y una
      DSN externa no requiere Docker. Probado con `lps setup` externo sin
      daemon Docker y tests de `Resolve`.
- [x] Contenedor PostgreSQL arranca con bootstrap separado y crea roles
      migrator/app con contraseñas distintas. Implementado y probado con un
      runner falso; el contenedor real queda BLOCKED.
- [x] El rol de aplicación no es superusuario, no tiene `BYPASSRLS`, no posee
      tablas protegidas y no puede elevar privilegios. Probado con PostgreSQL
      18.7 real y SQL directo.
- [x] La etapa `secure` ejecuta el probe con la DSN exacta de `.env` y falla
      cerrado en SaaS. `lps verify` la repite.
- [x] Migraciones usan la DSN migrator guardada en `.lps/migrate.env` (0600).
      Go y Rust ejecutaron migraciones y tests con ella.
- [x] Journal atómico, corrupción explícita y reconciliación tras caída.
      Tests unitarios; contenedor real BLOCKED.
- [x] Dos proyectos con el mismo nombre no colisionan. Test del identificador
      por ruta.
- [x] Lock con `flock`/LockFileEx: no se roba un lock vivo. Tests de lock vivo,
      liberación y journal corrupto.
- [x] Ctrl+C propaga contexto a `new`/`setup`/descargas y no deja huérfanos.
      `lps dev` real con SIGINT: salida 0, sin listeners ni procesos.
- [x] `lps dev` valida readiness real, abre una vez y limpia su grupo. Test de
      orden de apertura y prueba real Linux.
- [x] Pruebas unitarias y de integración verdes; PostgreSQL real ejecutado.
- [ ] Windows/macOS dev loop, Docker real, disco lleno y corte de red:
      BLOCKED/NOT RUN; documentado en la aceptación.

## Evidence

- Baseline 2026-12-07: HEAD `0d8fb0b`, árbol limpio; `go test ./...` verde.
- Confirmado en código: `services.ensureServer` usaba `POSTGRES_USER` igual al
  usuario runtime; `setup.performInstall` fijaba
  `Docker: manifest.Database != "sqlite"` y `context.Background()`;
  `acquireLock` robaba locks de más de 6 h; el journal de servicios ignoraba
  errores de escritura.
- PostgreSQL 18.7 real, puerto 55432, identidades provisionadas con el SQL
  nuevo: `app_demo_go_fe77ffad`/Rust `app_demo_rust_699a5d2b` con
  `rolsuper=f`, `rolbypassrls=f`, `rolcreatedb=f`; migrator con `createdb=t`.
- Go SaaS externo: `lps setup` completo (services, migrate, secure 8 tablas,
  admin, frontend, backend, verify). `lps verify` repitió el gate.
- Rust SaaS externo: `lps setup` completo; `secure` 6 tablas; `tests/rls.rs`
  pasa con la conexión migrator bajo FORCE RLS.
- Prueba SQL con la DSN de aplicación:
  `select count(*) from starter_documents` sin tenant → 0; inserción cruzada →
  `new row violates row-level security policy`; `set role migrator` →
  `permission denied`; `disable row level security` y `owner to app` →
  `must be owner`.
- Gate negativo: se concedió `SUPERUSER` temporalmente al rol runtime;
  `lps verify --fast` respondió `the runtime role is a superuser and bypasses
  every RLS policy`; se restauró `NOSUPERUSER`.
- `lps dev` sobre la app Go: readiness, `/up` 200, `/login` 200,
  `/api/version` 200; SIGINT → exit 0, sin procesos ni puertos propios.
- Tests nuevos: `TestVerifyPostgresAgainstRealDatabase`,
  `TestVerifyPostgresRejectsElevatedRuntime`, `TestPostgresContainerSeparatesRoles`,
  `TestMySQLContainerUsesDefaultsFile`, `TestLegacyManagedContainerIsNotDuplicated`,
  `TestCorruptInstallJournalIsExplicit`, `TestDevOpensBrowserOnlyAfterReadiness`,
  `TestFailedGoExtractionKeepsPreviousInstallation`,
  `TestInstallRustReusesExistingRustupAndKeepsDefault`,
  `TestTenancyPreflightBlocksUninspectableS3Storage`.
- CI run `47888765079` (commit `c7b5b3d`): 22/22 jobs green, including
  PostgreSQL admin/saas for Go and Rust with the restricted-role script and
  the portable Ubuntu/Windows/macOS apps. `GOOS=windows` and `GOOS=darwin`
  cross-builds green.
- G15 fault injection: `internal/oslock` shared by install and toolchains;
  abrupt-kill lock release, live-owner refusal, truncated HTTP, extraction
  write failure keeping the previous install, concurrent toolchain installs
  and cancelled installs tested. Physical ENOSPC/real network cut remain
  **NOT RUN**.
- BLOCKED: Docker daemon ausente (`/var/run/docker.sock` no existe; rootless
  Docker sin `rootlesskit`/`slirp4netns`) → contenedor real no ejecutado.
  Windows/macOS dev loop no disponible. Disco lleno y corte de red no
  simulados físicamente.

## Prepared acceptance harnesses (2026-12-07)

No v1.0 release is prepared or published.

- **Docker**: CI run `47914016736` passed the managed PostgreSQL harness for
  Go and Rust. `scripts/acceptance-docker.sh` creates Go/Rust Studio Admin SaaS
  projects with LPS-managed PostgreSQL, checks the container role
  (`rolsuper=f`, `rolbypassrls=f`, `rolcreatedb=f`), creates a second project
  with the same name, stops the first container and requires
  `lps setup --force --skip-install --skip-build --skip-verify --skip-admin`
  to reconcile it. `acceptance.yml` runs it for Go and Rust. Not executed on
  this host because the daemon is absent.
- **Windows/macOS dev**: CI run `47914016736` passed the dev-loop on Ubuntu,
  Windows and macOS (macOS first attempt timed out; the rerun passed). `scripts/dev-loop-check.mjs` starts the real `lps dev`,
  waits for the readiness line, checks `/up` and `/login`, then uses SIGINT on
  Unix and `taskkill /T` on Windows; it requires the port to be free afterwards.
  `acceptance.yml` runs it on Ubuntu, Windows and macOS. The Linux run passed
  (`{"status":"ok","platform":"linux","stop":"SIGINT"}`); Windows/macOS await
  dispatch. Windows now creates a new process group and kills the tree.
- **S3**: `lps capabilities add tenancy --storage-inventory <file>` accepts a
  read-only, reviewed inventory instead of holding bucket credentials.
  `scripts/s3-inventory.sh` lists with AWS CLI pagination and subtracts the
  owned keys. Local evidence: no inventory → fail-closed with the flag hint;
  two unowned objects → conflict `s3 objects scopes/0/: 2`; empty inventory →
  plan, exit 0. `acceptance.yml` runs the same flow against S3Mock.

## Next

Dispatch `acceptance.yml` on a runner, attach the logs to
`docs/verification/v1-acceptance.md` and only then close G05/G16/G08.
Registrar la evidencia en `docs/verification/v1-acceptance.md` y el ledger;
repetir G03/G04 en un host limpio y G05/G16 en un runner con Docker y sesión
gráfica cuando estén disponibles.
