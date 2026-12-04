---
author: Juan
branch: main
status: done
---
# TUI del asistente `lps`

## Intent

El brief pide un asistente interactivo y el usuario señala que no hay TUI. El `wizard` actual es un cuestionario de líneas (`bufio`), no una interfaz de terminal. Convertirlo en una TUI real con navegación por teclado, defaults inteligentes y resumen final, sin cambiar el modo no interactivo ni JSON.

## Scope

Incluye:

- TUI para `lps` y `lps new` cuando faltan decisiones y hay terminal.
- Framework, nombre, target, template, base de datos, perfil y confirmación.
- Opciones compatibles y defaults; el usuario puede cancelar con `Esc`/`Ctrl+C`.
- Fallback no interactivo intacto: `--yes`, `--json`, `LPS_NO_INTERACTIVE`.
- Prueba en PTY que genere una app real.

No incluye:

- Cambiar la resolución/validación del catálogo.
- Añadir capacidades nuevas al producto generado.
- Sustituir `lps setup`, `doctor`, `dev` o `verify`.

## Checklist

- [x] Dependencia TUI (`huh/v2 v2.0.3`, Bubble Tea v2) y modelo de pasos.
- [x] `lps`/`lps new` abren la TUI solo si falta configuración y hay TTY.
- [x] Defaults y opciones compatibles; confirmación final autoriza la generación una sola vez.
- [x] `--yes`, `--json` y `LPS_NO_INTERACTIVE` siguen sin TUI.
- [x] `go test ./...` y `go build ./...` pasan.
- [x] Smoke PTY: navegar y generar apps reales Studio Admin y Clean, incluida entrada de nombre.
- [x] README documenta la TUI.
- [x] Responsive: ancho adaptable, suelo `50x12`; prueba a 60x20 y 48x10.
- [x] Accesibilidad: `LPS_ACCESSIBLE=1`, `NO_COLOR`, `LPS_THEME`; flujo accesible completo y review estático.

## Evidence

- `huh/v2 v2.0.3` + Bubble Tea v2, inline (sin alternate screen) para preservar el shell; `internal/cli/tui.go`.
- PTY 80x24: generó `/tmp/lps-tui-smoke3` con defaults, `/tmp/lps-tui-name` escribiendo el nombre y `/tmp/lps-tui-clean` con Clean/Clean.
- PTY 50x12 y 60x20: generaron apps; PTY 48x10: `terminal too small: need 50x12 (current 48x10)`.
- Accesible (`LPS_ACCESSIBLE=1`) a 40x10: flujo completo generó una app y mostró el resumen Review; `NO_COLOR=yes` no emitió secuencias SGR de color; `LPS_THEME` fija el tema.
- Revisión corregida: perfil y target se normalizan antes del Review; `--profile admin` + Clean muestra Clean/Clean; `My App` sin target resuelve `my-app`; Examples no se ofrece en Clean.
- `LPS_NO_INTERACTIVE=1 ... --yes` generó sin abrir la TUI.
- `go test ./...` y `go build ./...` pasan; tests unitarios cubren defaults, opciones template/profile, review y `--yes`.
- El binario global se reinstalará después del commit para que `lps` incluya la TUI.

## Next

Commit, reinstalar el binario global y verificar `lps` desde el PATH.
