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
- Sustituir infraestructura externa no disponible en el host: el runner de CI
  aporta Docker y Windows/macOS; la evidencia se adjunta en la aceptación.

## Checklist

- [x] `Resolve` decide fuente de servicio antes del plan de toolchains y una
      DSN externa no requiere Docker. Probado con `lps setup` externo sin
      daemon Docker y tests de `Resolve`.
- [x] Contenedor PostgreSQL arranca con bootstrap separado y crea roles
      migrator/app con contraseñas distintas. Runner falso y contenedor real:
      CI `47934327059` `docker-provisioner` para Go y Rust.
- [x] El rol de aplicación no es superusuario, no tiene `BYPASSRLS`, no posee
      tablas protegidas y no puede elevar privilegios. Probado con PostgreSQL
      18.7 real y SQL directo.
- [x] La etapa `secure` ejecuta el probe con la DSN exacta de `.env` y falla
      cerrado en SaaS. `lps verify` la repite.
- [x] Migraciones usan la DSN migrator guardada en `.lps/migrate.env` (0600).
      Go y Rust ejecutaron migraciones y tests con ella.
- [x] Journal atómico, corrupción explícita y reconciliación tras caída.
      Tests unitarios y contenedor real en CI `47934327059`.
- [x] Dos proyectos con el mismo nombre no colisionan. Test del identificador
      por ruta.
- [x] Lock con `flock`/LockFileEx: no se roba un lock vivo. Tests de lock vivo,
      liberación y journal corrupto.
- [x] Ctrl+C propaga contexto a `new`/`setup`/descargas y no deja huérfanos.
      `lps dev` real con SIGINT: salida 0, sin listeners ni procesos.
- [x] `lps dev` valida readiness real, abre una vez y limpia su grupo. Test de
      orden de apertura y prueba real Linux.
- [x] Pruebas unitarias y de integración verdes; PostgreSQL real ejecutado.
- [x] Windows/macOS dev loop y Docker real: CI `47934327059` pasó el
      `dev-loop` en Ubuntu, Windows y macOS y los contenedores PostgreSQL y
      MySQL administrados para Go y Rust.
- [x] MySQL administrado: espera del servidor final por TCP, SQL por stdin y
      grant del migrator sobre sus copias de test; `lps setup` y la etapa
      `verify` verdes.
- [x] Inventario S3 por el driver de la app: `starter:storage:inventory` en Go
      (`path`) y Rust (`object_key`), fail-closed sin disco alcanzable,
      conflicto con dos objetos sin dueño y plan vacío contra S3Mock.
- [ ] Disco lleno físico, corte de red y la matriz de fallos/navegador de G16:
      NOT RUN; documentado en la aceptación.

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
- CI run `47934327059` (commit `ebb0ac6`, 17/17 green): managed PostgreSQL and
  MySQL for Go/Rust; `s3-provisioner` with the Go and Rust application driver;
  two unowned S3 objects conflict, unreachable disk fails closed, reviewed
  inventory and empty plan; dev-loop Ubuntu/Windows/macOS; clean-install and
  platform installs. The MySQL jobs completed `lps setup` through migrate,
  admin, frontend, backend and `go test`/`cargo test` with the restricted
  migrator and runtime roles.
- MySQL fixes: wait for the final TCP listener (the initialization server
  answers a socket ping before the password exists), feed `mysql` the script
  through stdin (a bare path is a database name), and grant the migrator only
  its numbered test-database copies. `TestMySQLProvisioningScopesTestCopiesToMigrator`
  and `TestMySQLDatabasePatternEscapesWildcards` pin the grant scope.
- S3 fixes: Go reads `path`, Rust reads `object_key`; both inventory commands
  use the app's configured disk and credentials. The S3 acceptance job fills
  the generated `.env` with S3Mock settings and fails closed when the app
  cannot list the bucket.
- The Windows dev harness now tolerates a `taskkill` race after readiness; the
  three-OS dev loop passed.
- G15 fault injection: `internal/oslock` shared by install and toolchains;
  abrupt-kill lock release, live-owner refusal, truncated HTTP, extraction
  write failure keeping the previous install, concurrent toolchain installs
  and cancelled installs tested. Physical ENOSPC/real network cut remain
  **NOT RUN**.
- Local host: Docker daemon ausente (`/var/run/docker.sock` no existe; rootless
  Docker sin `rootlesskit`/`slirp4netns`). The real container evidence is CI
  `47934327059`; Windows/macOS dev also ran there. Physical disk-full and a
  real network cut remain NOT RUN; G16 browser-visual/full failure matrix
  remains NOT RUN.

## Executed acceptance harnesses (2026-12-07)

No v1.0 release is prepared or published.

- **Docker**: CI run `47934327059` passed the managed PostgreSQL and MySQL
  harness for Go and Rust. `scripts/acceptance-docker.sh` creates Studio Admin
  SaaS projects with LPS-managed databases, checks the PostgreSQL container
  role (`rolsuper=f`, `rolbypassrls=f`, `rolcreatedb=f`), the MySQL runtime DML
  and migrator test-copy grant, creates a second project with the same name,
  stops the first container and requires `lps setup --force --skip-install
  --skip-build --skip-verify --skip-admin` to reconcile it. The local host has
  no daemon; the CI runner supplied it.
- **Windows/macOS dev**: CI run `47934327059` passed the dev-loop on Ubuntu,
  Windows and macOS. `scripts/dev-loop-check.mjs` starts the real `lps dev`,
  waits for readiness, checks `/up` and `/login`, then uses SIGINT on Unix and
  `taskkill /T` on Windows (tolerating a race when the process already exited);
  it requires the port to be free afterwards.
- **S3**: the generated Go and Rust apps now answer
  `starter:storage:inventory`; `lps capabilities add tenancy` runs it with the
  app's disk and credentials and fails closed when the disk is unreachable.
  The reviewed `--storage-inventory <file>` path remains as the offline
  fallback. CI run `47934327059` exercised the application driver, the
  two-unowned conflict, the unreachable-disk failure and the empty plan against
  S3Mock.

## Next

The requested MySQL and S3-driver closure is complete. Remaining v1 gates:
the physical journal failure matrix (G15) and the G16 browser-visual/full
per-OS failure matrix. Record the evidence in
`docs/verification/v1-acceptance.md` and the ledger; do not publish a v1.0 tag
until those are executed or the owner approves a reduced scope in writing.
