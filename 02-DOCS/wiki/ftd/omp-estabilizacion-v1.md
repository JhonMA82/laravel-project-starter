---
author: Juan
branch: main
status: in-progress
---
# Estabilización v1 encargada por el propietario

## Intent

El encargo `OMP estabilización final` (SHA auditado
`047e9f32dac71011f1ba766807512192ba9d7a54`) exige cerrar las regresiones
residuales y entregar un candidato verificable a v1.0 sin rediseñar el
producto. El encargo es la especificación vinculante: este documento solo
registra el alcance, el método de prueba y la evidencia ejecutada.

El texto íntegro del encargo fue entregado fuera del repositorio
(`~/Downloads/laravel-project-starter-omp-estabilizacion-final.md`); este
documento conserva el alcance y los criterios vinculantes sin copiar sus
menciones históricas a Python, que el Legacy Removal Gate prohíbe en disco.

## Scope

Incluye, en el orden del encargo:

- P0: corregir el lint `clippy::needless_question_mark` de Rust Studio y
  reproducir la verificación del artefacto.
- P0: completar la matriz de datos 8 perfiles × 3 bases (24 combinaciones) en
  CI, con verificación general y aceptación sobre el mismo SHA.
- P0: endurecer la verificación PostgreSQL (atributos, propiedad,
  `FORCE RLS`, políticas, conjunto de tablas) y probarla en negativo.
- P1: homologar el inventario S3 (`unowned` y `missing`), validar contrato,
  ámbito, prefijo y vigencia, y fallar cerrado.
- P1: cubrir ENOSPC y corte de red reales de G15, o mantener G15 bloqueado con
  runbook ejecutable.
- P1: ampliar G16 a Go y Rust en los tres SO, con cierre normal y fallos.
- P1: instalar sin herramientas previas, distribución firmada y evidencia
  funcional de skills/capacidades dentro del alcance ya aprobado.
- Documentar G01–G20 con estado real y limitaciones exactas.

No incluye:

- Publicar releases, tags o claves oficiales; ni cambiar secretos remotos.
- Reabrir la arquitectura, el catálogo o el frontend compartido.
- Declarar PASS una prueba que no se ejecutó.

## Checklist

- [x] Clippy: la transacción de `storage_inventory.rs` devuelve el `Result` sin
      `Ok(...?)`; una app Rust Studio generada pasa `cargo fmt --all --
      --check`, `cargo clippy --locked --all-targets -- -D warnings`,
      `cargo test --locked`, `npm run types:check`, `npm run build` y
      `lps verify`. Prueba: logs locales y job de CI del SHA candidato.
- [x] PostgreSQL: `CheckPostgresRole` y `VerifyPostgres` comparten reglas;
      se rechazan `CREATEDB`, propiedad de base/esquema/tabla, `CREATE` en
      esquema, ausencia de `FORCE RLS`, políticas esperadas ausentes,
      privilegios extra o de `PUBLIC`, y tablas tenant esperadas ausentes.
      Prueba: tests unitarios y PostgreSQL real con DSN runtime (positivo y
      negativos 1–6 del encargo).
- [x] Matriz: verificación general cubre 24/24 combinaciones y la aceptación
      compila y verifica Rust Studio, de modo que un lint de Studio no pueda
      pasar desapercibido. Prueba: workflows y ejecuciones enlazadas.
- [x] Inventario S3: `unowned` y `missing` bloquean la activación; el archivo
      declara `complete`, `generated_at`, disco y prefijo válidos; un JSON
      vacío o incompleto se rechaza; el contexto de la CLI se propaga.
      Prueba: tests de `internal/upgrade` y S3Mock en CI.
- [x] G15: ENOSPC y corte de red reales ejecutados en un entorno desechable, o
      G15 se conserva BLOCKED con runbook reproducible y motivo concreto.
      Prueba: logs del entorno o runbook y clasificación final.
- [x] G16: el harness `dev-loop-check.mjs` cubre Go y Rust en Linux, Windows y
      macOS, cierre normal, readiness, navegador y fallos. Prueba: salida del
      harness por combinación y jobs de CI.
- [x] Documentación y cierre: `v1-acceptance.md`, runbook, ledger y tabla
      G01–G20 actualizados con SHA, comandos y resultados reales.

## Evidence

- HEAD inicial: `047e9f32dac71011f1ba766807512192ba9d7a54`.
- Clippy: app Rust Studio generada en `/tmp/lps-rust-inventory`; con el
  toolchain fijado `1.99.0`: `cargo fmt --all -- --check`, `cargo clippy
  --locked --all-targets -- -D warnings`, `cargo test --locked` (14 tests, 9
  suites), `npm run types:check`, `npm run build` y `lps verify` PASS.
- Clippy en la app anterior `/tmp/lps-rust-proof`: mismas comprobaciones PASS;
  `lps verify` PASS.
- Go: app `/tmp/lps-go-inventory` generada; `go build ./...`, `go vet ./...`,
  `go test ./...` y `lps verify` PASS.
- Creator: `gofmt -l cmd internal` vacío; `go build ./...`, `go test ./...`,
  `go vet ./...` y `go run ./cmd/legacy-check --root .` PASS.
- G16 Linux: harness real contra Go Studio y Rust Studio con puerto ocupado,
  fallback, `/up`, `/login`, cierre por SIGINT y `--browser-shim`; ambos PASS
  (`{"status":"ok","platform":"linux","backend":"laravel-go"}` y
  `laravel-rust`, `browser":"ok: instrumented launcher"`). El primer intento
  destapó que `lps dev` exportaba `PORT` en vez de `SERVER_PORT`; corregido.
- G16 Windows Go (run `47958142732`, job `147113663512`): puerto 53135 ocupado
  → 53136, readiness, `/up`, `/login`, parada por `.lps/dev.stop` y puerto
  liberado; PASS. El intento `--browser-shim` informa `not-run` en Windows, sin
  fingir una apertura gráfica. El cierre forzado ya no cuenta como PASS.
- PostgreSQL real: la primera ejecución del job `postgres-security` destapó dos
  fallos del test (la transacción quedaba abortada tras el INSERT cruzado y un
  `GRANT ... TO PUBLIC` sin propiedad solo emite un warning). Corregido con
  savepoint y verificación del estado efectivo; el SHA candidato `82a8aed`
  vuelve a ejecutar el job.
- Aceptación `47960215179` sobre `9355323`: **26/26 jobs verdes**
  (build, clean-install Go/Rust, studio-verify Go/Rust admin/SaaS/Enterprise,
  dev-loop Go/Rust × Ubuntu/Windows/macOS, S3, Docker PostgreSQL/MySQL,
  platform install). Windows Go y Rust pasan el ciclo real; el navegador
  instrumentado queda `not-run` en Windows y `ok` en Linux/macOS.
- Verificación `47960203005` sobre `9355323`: 27/29; fallan Go Enterprise y
  Rust Enterprise PostgreSQL. Go: los tests de webhooks insertaban filas tenant
  sin abrir la transacción RLS, corregido con `tenant.WithDBTenant`. Rust: el
  gate exigía `starter_webhook_endpoints`/`deliveries`, que Rust no instala;
  el conjunto esperado ahora es por backend (Rust solo `starter_webhook_inbox`).
  El catálogo marca `webhooks` como `partial`: Rust solo implementa webhooks
  entrantes; la entrega saliente de Rust queda pendiente de decisión del
  propietario. Los tests Go Enterprise de webhooks pasan en SQLite.
- CI final en curso: verificación `47962372977` y aceptación `47962381921`
  sobre `1a9c2a1742d01333953a38ff3dc0da3cb07e10e5`.
- PostgreSQL: tests unitarios del gate PASS; los tests de integración con
  PostgreSQL real (roles privilegiados, ownership, RLS, políticas, aislamiento
  y escalada) están añadidos y se ejecutarán en el job `postgres-security`.
- S3: tests de `internal/upgrade` PASS (missing, unowned, evidencia completa,
  vigencia, prefijo, solapamiento y recálculo con claves del migrator).
- CI final: verificación `47962372977` **29/29** y aceptación `47962381921`
  **26/26** sobre `1a9c2a1`. Matriz 24/24, `postgres-security` real, S3Mock,
  `studio-verify` Go/Rust admin/SaaS/Enterprise y dev-loop Go/Rust en
  Ubuntu/Windows/macOS.
- Windows Rust: puerto 55872→55873 y 55901→55902, readiness, `/up`, `/login`,
  parada por `.lps/dev.stop` y puerto liberado. El navegador instrumentado es
  `not-run` en Windows y `ok` en Linux/macOS; no se presenta como apertura
  gráfica.
- G15 sigue **BLOCKED** en este host (sin Docker ni volumen/red desechable);
  el runbook ejecutable está en `docs/verification/blocked-gates-runbook.md`.
- Rust outgoing webhooks: el catálogo queda `partial`; solo hay webhooks
  entrantes firmados en Rust. Decisión del propietario pendiente, no reducción
  silenciosa.
- Veredicto: **v1.0 pendiente de aceptación** por G15, el browser Windows, el
  rerun del bundle firmado (G17), el host limpio Windows/macOS (G04) y la
  capacidad Rust outgoing. Las suites del candidato están verdes.

## Next

El propietario decide si acepta las limitaciones documentadas (G15 BLOCKED,
G16 browser Windows NOT RUN, G17 bundle firmado no repetido, G04 host limpio
Windows/macOS no ejecutado y Rust outgoing pendiente). Sin esa decisión, el
veredicto sigue siendo v1.0 pendiente de aceptación; no se publica release ni
tag.
