---
author: Juan José
branch: main
status: done
---
# Prompt de contraseña del administrador: reintentar y generar

## Intent

`lps setup` y `lps new` piden la contraseña del administrador inicial. El mínimo de 16 bytes es deliberado — es la cuenta con `*`, y NIST 800-63B-4 §3.1.1.2 pide 15 para single-factor — pero el prompt actual convierte un typo en un fallo del setup: `promptAdmin` devuelve error si la contraseña es corta o no coincide, y el flujo aborta en la etapa admin después de migrar. Además obliga a inventar una contraseña válida sin ofrecer una alternativa.

El cambio mantiene la política 16–72 bytes y arregla el prompt: reintenta en el mismo sitio y, con Enter, genera una contraseña aleatoria de 26 caracteres que se muestra una vez.

## Scope

Incluye:

- `internal/cli/setup.go`: reintento de contraseña corta, de más de 72 o no coincidente; generación con Enter.
- `internal/cli/cli_test.go`: test del ciclo del prompt con un lector guionizado.
- `docs/getting-started/README.md`: una línea sobre Enter.

No incluye:

- Bajar el mínimo de 16, ni tocar el seed Go/Rust o el registro/reset de las apps generadas.
- Guardar la contraseña generada en `.env` o en disco.
- Cambiar el flujo no interactivo (`STARTER_ADMIN_*`).

## Checklist

- [x] El prompt reintenta una contraseña corta, una de más de 72 y una que no coincide: `go test ./internal/cli -run TestAskAdminPassword` verde.
- [x] Enter genera una contraseña de 26 caracteres y la muestra una vez, sin escribirla a disco: `TestAskAdminPasswordGeneratesOnEmptyInput` verde.
- [x] `go build ./...` y `go test ./internal/cli ./internal/install` verdes.
- [x] `rsc risk` consultado; reviewer si el tier es ≥1: tier 1, `AdminPromptReview` → APPROVE WITH NITS.
- [x] Evidencia y commit en `main`: `cd4dff6`.

## Evidence

- `go test ./internal/cli -run TestAskAdminPassword -v`: reintentos (4 subtests), generación y errores de lectura (2 subtests) PASS.
- `go build ./...` OK y `go test ./...` verde (49 s, tras corregir los nits).
- `rsc risk`: `tier 1`, clases `default, docs`, 1 reviewer; archivos `internal/cli/cli_test.go` e `internal/cli/setup.go`.
- Reviewer tier 1 `AdminPromptReview` sobre el diff `2e9f11f...`: **APPROVE WITH NITS**. Nits corregidos:
  - Copy: "characters" → "bytes" en prompt, errores, README y asserts.
  - Tests: `TestAskAdminPasswordStopsOnReadError` cubre EOF en el primer prompt y en la repetición.
  - Generación: el test cuenta exactamente una aparición de la contraseña, no solo una.
- Commit `cd4dff6` (2026-12-07) en `main`: código, tests, README y esta ficha.

## Next

En `main`: `cd4dff6` (2026-12-07).
