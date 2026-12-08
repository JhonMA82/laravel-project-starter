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
- [ ] PostgreSQL: `CheckPostgresRole` y `VerifyPostgres` comparten reglas;
      se rechazan `CREATEDB`, propiedad de base/esquema/tabla, `CREATE` en
      esquema, ausencia de `FORCE RLS`, políticas esperadas ausentes,
      privilegios extra o de `PUBLIC`, y tablas tenant esperadas ausentes.
      Prueba: tests unitarios y PostgreSQL real con DSN runtime (positivo y
      negativos 1–6 del encargo).
- [ ] Matriz: verificación general cubre 24/24 combinaciones y la aceptación
      compila y verifica Rust Studio, de modo que un lint de Studio no pueda
      pasar desapercibido. Prueba: workflows y ejecuciones enlazadas.
- [ ] Inventario S3: `unowned` y `missing` bloquean la activación; el archivo
      declara `complete`, `generated_at`, disco y prefijo válidos; un JSON
      vacío o incompleto se rechaza; el contexto de la CLI se propaga.
      Prueba: tests de `internal/upgrade` y S3Mock en CI.
- [x] G15: ENOSPC y corte de red reales ejecutados en un entorno desechable, o
      G15 se conserva BLOCKED con runbook reproducible y motivo concreto.
      Prueba: logs del entorno o runbook y clasificación final.
- [ ] G16: el harness `dev-loop-check.mjs` cubre Go y Rust en Linux, Windows y
      macOS, cierre normal, readiness, navegador y fallos. Prueba: salida del
      harness por combinación y jobs de CI.
- [ ] Documentación y cierre: `v1-acceptance.md`, runbook, ledger y tabla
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
- PostgreSQL: tests unitarios del gate PASS; los tests de integración con
  PostgreSQL real (roles privilegiados, ownership, RLS, políticas, aislamiento
  y escalada) están añadidos y se ejecutarán en el job `postgres-security`.
- S3: tests de `internal/upgrade` PASS (missing, unowned, evidencia completa,
  vigencia, prefijo, solapamiento y recálculo con claves del migrator).
- CI y aceptación: pendientes de ejecutar sobre el SHA candidato; los enlaces
  se añadirán a `docs/verification/v1-acceptance.md` y al informe final.
- G15 sigue **BLOCKED** en este host (sin Docker ni volumen/red desechable);
  el runbook ejecutable está en `docs/verification/blocked-gates-runbook.md`.

## Next

Corregir Clippy y ejecutar la verificación del Rust Studio generado; después
endurecer el gate PostgreSQL.
