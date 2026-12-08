---
author: Juan José
branch: main
status: done
---
# Instalación completa en la TUI, con credenciales y progreso

## Intent

El asistente de `lps new` termina en la confirmación: la instalación sigue con líneas de texto plano y las credenciales del administrador nunca forman parte de la TUI. Peor aún, al confirmar el asistente se pone `yes=true`, así que `performInstall` no instala `promptAdmin`; la etapa admin falla si el operador no exportó `STARTER_ADMIN_*`.

El cambio lleva el proceso completo a la TUI: el asistente pide nombre, email y contraseña del administrador (vacía = se genera), la instalación corre dentro de un modelo Bubble Tea con estado por etapa, spinner y barra de progreso, y la pantalla final muestra el email y, si se generó, la contraseña una sola vez.

La TUI sigue la skill [`gfargo/tui-design-skill`](https://github.com/gfargo/tui-design-skill): inline (sin alternate screen), suelo 50×12 con estado `terminal too small`, spinner Braille, barra con porcentaje y conteo, fallback ASCII con `LPS_ASCII=1`, modo plano con `LPS_ACCESSIBLE`, tiempo transcurrido y recibo final con las credenciales.

## Scope

Incluye:

- `internal/cli/tui.go`: campos de administrador en el asistente, validación 16-72 bytes, generación con Enter/vacío.
- `internal/cli/install_tui.go`: modelo de progreso, spinner, barra, estados por etapa y pantalla final.
- `internal/cli/new.go`: usar las credenciales recogidas y ejecutar la instalación en la TUI.
- `internal/install/install.go`: `Stages(options)` para conocer el pipeline habilitado.
- `internal/cli/setup.go`: extraer `buildInstallOptions` para compartir las opciones sin cambiar `setup`.
- Tests de `Stages`, del estado del asistente y del modelo de progreso.
- Una línea en `docs/getting-started/README.md`.

No incluye:

- Llevar la TUI a `lps setup` (sigue con prompt y progreso de texto).
- Bajar el mínimo de 16 bytes ni tocar el seed o los formularios de las apps.
- Escribir la contraseña en `.env` o en disco.
- Arrancar el servidor de desarrollo dentro de la TUI.
- Cambiar las etapas o su orden.

## Checklist

- [x] `install.Stages` devuelve solo las etapas habilitadas, en orden: test de tabla verde.
- [x] El asistente pide las credenciales cuando la etapa admin va a correr; vacío genera 26 caracteres; sin escribir nada a disco: tests de `tuiState`.
- [x] La instalación de `lps new` corre en el modelo de progreso, marca cada etapa y anima spinner/barra: tests del modelo verdes.
- [x] La pantalla final muestra el email del admin y la contraseña generada exactamente una vez; un fallo muestra la etapa fallida.
- [x] A 50×12 ninguna línea desborda y por debajo se muestra `terminal too small`.
- [x] `LPS_ASCII=1` usa barra/spinner ASCII; `LPS_ACCESSIBLE`/`TERM=dumb` y `--yes` conservan el flujo plano, con las credenciales recogidas si hubo asistente.
- [x] `go build ./...` y `go test ./...` verdes; `rsc risk` consultado y reviewer si el tier es ≥1: tier 1, `TUIInstallReview` → APPROVE WITH NITS.
- [x] Evidencia y commit en `main`: `7611211`.

## Evidence

- `go test ./internal/cli -run 'TestInstallProgress|TestInstallUsesTUI|TestPlain|TestTUIAdmin|TestTUIState' -v`: tests del progreso, rama/recibo y asistente, PASS.
- `go test ./internal/install -run TestStages -v`: 5 subtests, PASS.
- `go build ./...` y `go test ./...`: verdes (46 s).
- PTY real 80×24 (`TERM=xterm-256color`, `stty rows 24 cols 80`, `lps new demo`): el asistente muestra `Administrator` con `Admin` / `admin@example.com`, contraseña y repetición vacías; la revisión; y la instalación dentro de la TUI con `Installing demo`, spinner, barra `33% 1/3` → `66% 2/3` y `ctrl+c cancel`. El smoke usó `--skip-install`; `migrate` falló por entradas de `go.sum` ausentes, no por la TUI, y la pantalla de fallo mostró `✗ Migrations` y el error. La línea final con la contraseña generada no se alcanzó en ese smoke; la cubre el test unitario.
- Probe accesible (`TERM` sin `xterm`): prompts numerados y grupo `Administrator`; sin barra, como corresponde al modo plano.
- `rsc risk`: `tier 1`, clases `default, docs`, 1 reviewer. Review round 1 (`TUIInstallReview`): **CHANGES REQUESTED** — 1 blocker (la contraseña generada nunca se mostraba en el fallback plano), 2 should-fix (estado final fuera del suelo de 50 columnas; Ctrl+C no mataba los nietos de `go run`/`cargo run`) y 1 nit (tests). Corregidos:
  - `installUsesTUI` + `plainAdminReceipt`: el fallback plano imprime el email y la contraseña generada una vez cuando la etapa admin terminó; tests de rama y recibo.
  - Líneas finales acotadas con `truncateText` y `firstLine`; tests de suelo para cancelado, fallido y contraseña generada.
  - `internal/proc` (`SetGroup`/`TerminateGroup`/`Run`) usado por los runners de install, services y envmgr; `dev.go` migrado; al cancelar se mata el grupo, no solo el hijo directo.
  - Tests de error sin etapas y de admin skipped.
- Review round 2 (`TUIInstallReview`): **CHANGES REQUESTED** — blocker residual (el recibo plano se perdía si fallaba una etapa posterior al admin), should-fix (el email largo desbordaba el suelo) y nit (sin test de `proc.Run`). Corregidos:
  - `plainInstallReport` se imprime antes del retorno del error, así un resultado parcial con `admin: done` y `frontend: failed` muestra el email y la contraseña; test dedicado.
  - El email del admin va en su propia línea, completo; el test de suelo usa un email de 38 celdas.
  - `internal/proc/proc_unix_test.go` cancela un shell con un nieto y comprueba que el nieto muere.
- `go test ./...` verde tras las correcciones; `go test ./internal/proc -v` PASS.
- Review round 3: **APPROVE WITH NITS**. Decisión sobre la cuestión abierta: el recibo muestra la contraseña generada también cuando la etapa `admin` quedó `failed`, con el aviso `(may not exist)`, porque `EnsureAdmin` pudo crear el usuario antes de fallar. El test de grupos de procesos se sincronizó con el PID y sondea `ESRCH` en vez de usar un sleep fijo y una comprobación inmediata. `go test ./...` verde.

## Next

Commit en `main`: `7611211` (2026-12-08).
