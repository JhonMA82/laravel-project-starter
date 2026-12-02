---
type: spec
title: Upstream Sync subsystem
description: Machine-readable provenance, three-way comparison and controlled sync for starter-owned upstream code.
tags: [sdd, spec, upstream]
timestamp: 2026-12-02T04:12:00Z
topic: sdd
slug: upstream-sync
status: approved-autopilot
branch: main
---

# Spec — Upstream Sync

## Problema y por qué

La procedencia de Laravel Rust, el skeleton, Studio Admin, Inertia y las skills oficiales está
dispersa en informes Markdown. No hay lock reproducible, ni detección automática, ni comparación de
tres vías. Una actualización de upstream puede sobrescribir adaptaciones o quedar sin verificar.

## Coste de no construirlo

Cada release 0.x obliga a repetir la auditoría manual; los archivos propios y las adaptaciones
dependen de memoria; no se puede demostrar qué revisión produjo el árbol actual; la CI no avisa de
cambios incorporados.

## La alternativa más barata

Dependabot/Renovate para Cargo y npm, y los informes actuales. No cubre código incorporado, no
preserva adaptaciones, no detecta cambios de licencia ni produce un plan verificable.

## Objetivos

- Un manifiesto y lock que registren fuentes, revisiones, licencias, mappings y políticas.
- Comandos no interactivos para estado, comprobación, diff, plan, sync, verify y report.
- Comparación A (lock) · B (local) · C (nuevo upstream) con conflictos explícitos.
- Protección absoluta de archivos propios y generados.
- Tests reproducibles con repositorios locales; nada de versiones inventadas.
- Automatización CI de solo lectura y sincronización controlada.

## Fuera de alcance

- Merge semántico automático de componentes Next.js/TanStack a Inertia.
- Actualizar aplicaciones generadas; ellas usan las herramientas oficiales.
- Auto-merge de actualizaciones incompatibles.
- Reescribir Cargo o npm.
- Sincronizar referencias conceptuales (Spatie, Ignite, Filament) como código.

## Users & context

Mantenedores del repositorio generador y CI. Trabajan en Linux, macOS o Windows, a menudo sin
interacción, y necesitan decidir si una revisión upstream es segura antes de tocar el árbol.

## Qué podrá hacer el usuario

Un mantenedor, en cualquier SO y sin interacción, ejecutará `python starter.py upstream <command>`.
`status` y `report` funcionan offline. `check` consulta remotos en modo lectura. `diff` y `plan` no
escriben. `sync` exige `--dry-run` o `--apply` explícito y selección opcional de fuentes. `verify`
ejecuta las puertas configuradas.

## Qué resultado obtiene

- Una tabla de estado por fuente y un informe Markdown/JSON.
- Un plan con cambios seguros, adaptaciones preservadas y conflictos nombrados.
- Aplicación transaccional: si falla, archivos y lock quedan como estaban.
- Un lock que solo avanza al completar la sincronización.

## Qué debe respetar

- `templates/base` y las aplicaciones generadas no contienen este subsistema.
- Los archivos con mapping `own` o `generated` no se escriben nunca.
- Cambios de licencia y dependencias incompatibles son bloqueos explícitos.
- No se confía en la red para `status`, `diff` local ni `report`.
- Los mensajes de error son accionables; las salidas de CI son deterministas.

## Cómo lo demuestra

Tests unitarios con repositorios git locales y un registro de paquetes simulado; ejecuciones CLI
reales sobre el repositorio; comprobación de que el lock actual coincide con las revisiones
publicadas; ejecución de los comandos en un árbol temporal.

## Behaviour

- `status` y `report` leen el lock y el caché local sin red.
- `check` consulta refs publicados y registra `unchanged`, `update`, `error` o `incompatible`.
- `diff` compara A/B/C y nombra añadidos, eliminados, modificados, adaptados, propios y conflictos.
- `plan` agrupa acciones seguras, preservadas, conflictos, bloqueos, manuales y referencias.
- `sync` aplica solo lo seguro; una interrupción restaura el estado y un conflicto no avanza el lock.
- `verify` ejecuta las puertas declaradas; `report` produce Markdown o JSON.

## Criterios de aceptación

- AC1: `upstream/sources.toml`, `mappings.toml`, `policies.toml` y `upstream.lock` parsean y cada
  fuente declara id, repo, tipo, revisión, licencia, estrategia y tests.
- AC2: `upstream status --json` lista cada fuente, revisión fijada, última comprobación y cambios
  locales sin acceder a la red.
- AC3: `upstream check` devuelve `unchanged` para el lock actual y `update` cuando un fixture avanza;
  un fallo de red se reporta como `error` sin excepción no controlada.
- AC4: `upstream diff --source X` produce `added`, `removed`, `modified`, `adapted`, `own` y
  `conflict`, y `license_changed` cuando cambia el archivo de licencia.
- AC5: `upstream plan` agrupa `safe`, `preserve`, `conflict`, `blocked` con rutas y razones.
- AC6: `upstream sync --dry-run` no modifica archivos ni lock.
- AC7: `upstream sync --apply` escribe cambios seguros, conserva adaptaciones y archivos propios;
  con conflictos no avanza el lock; repetir no cambia nada.
- AC8: una escritura inyectada que falla restaura el estado previo (archivos y lock).
- AC9: `upstream verify` ejecuta las puertas configuradas y devuelve código distinto de cero si falla.
- AC10: `upstream report --json` y Markdown contienen fuentes, lock, plan y verificación.
- AC11: los tests cubren fuente sin cambios, actualización, añadido, eliminado, modificado upstream,
  modificado local, compatible, conflicto, licencia, dependencia incompatible, red, interrupción,
  archivos propios, dry-run e idempotencia.
- AC12: `grep -R "upstream" templates/base/tools/starter.py` no añade el comando; una app generada
  no incluye `upstream/`, `tools/upstream.py` ni workflows upstream.
- AC13: workflows `upstream-monitor.yml` y `upstream-verification.yml` tienen permisos mínimos,
  ejecución programada/manual y no hacen auto-merge.

## Points to clarify

- **suposición tomada** — el lock fija commits inmutables para git y versiones exactas para
  crate/npm; `check` compara contra el ref de seguimiento. *Base:* el encargo exige procedencia
  verificable sin duplicar repos completos.
- **suposición tomada** — un cambio de licencia se detecta comparando el archivo mapeado como
  `license` entre A y C. *Base:* el lock registra la licencia y el archivo de origen.
- **decisión diferida** — resolución asistida por OMP de conflictos semánticos de Studio Admin.
- **área no formulable** — política futura cuando Laravel Rust 1.0 estabilice APIs.
