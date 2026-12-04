---
author: Juan
branch: main
status: done
---
# Dependencias faltantes al arrancar `dev`

## Intent

Una app Rust generada y abierta sin ejecutar `lps setup` falla al ejecutar `laravel dev`/`npm run dev` con `concurrently: command not found`. El error es real y engañoso: `concurrently` está declarado, pero `node_modules` no existe. Hay que diagnosticarlo antes de tocar nada y convertir el fallo en una acción clara.

## Scope

Incluye:

- Reproducir con una app generada sin `lps setup`.
- Preflight en `lps dev` con instrucción de `lps setup`/`npm ci`.
- `predev` en los cuatro templates para que `npm run dev`/`laravel dev` explique lo mismo.
- Test de regresión y evidencia PTY/CLI.
- Documentar que `lps dev` asume dependencias instaladas.

No incluye:

- Instalar dependencias automáticamente durante `dev` (decisión: no ocultar una instalación pesada).
- Cambiar `lps setup` ni migraciones.
- Arreglar `laravel dev`, que es el CLI de Laravel y ejecuta el script npm del proyecto.

## Checklist

- [x] Causa reproducida y aislada: `node_modules` ausente; `concurrently` está declarado en devDependencies.
- [x] `lps dev` falla claro sin `node_modules`.
- [x] `predev` claro en Go/Rust Clean/Studio.
- [x] Test de regresión (`TestDevRequiresFrontendDependencies`).
- [x] README y guía de inicio.
- [x] `go test ./...`, `go build ./...` y prueba manual.
- [x] Commit, push y reinstalación global (verificado al cerrar).

## Evidence

Reproducción: app Rust sin `node_modules`; `npm run dev` y `laravel dev` imprimen `sh: line 1: concurrently: command not found`; `lps dev` imprime el mismo error y espera el health check. `node_modules/.bin/concurrently` no existe. `lps setup` ejecuta `npm ci` y lo instala.

Fix verificado en app nueva sin setup:

```text
npm run dev
> predev
Frontend dependencies are missing. Run lps setup (or npm ci) in this project, then retry.
exit=1
```

`laravel dev` da el mismo mensaje; `lps dev` da:

```text
error: frontend dependencies are missing in <app>; run `lps setup --target <app>` or `npm ci` in that directory before `lps dev`
```

No se instaló nada automáticamente: `setup`/`npm ci` siguen siendo la decisión explícita. La app existente del usuario necesita `npm ci` o `lps setup`; las apps nuevas ya llevan el `predev`.

## Next

El usuario debe ejecutar `lps setup` (o `npm ci`) en su proyecto existente; las apps nuevas ya muestran la instrucción. Reproducción: `lps dev` y `npm run dev` sin dependencias fallan con mensaje claro; tras `npm ci`, `npm run dev` arranca.
