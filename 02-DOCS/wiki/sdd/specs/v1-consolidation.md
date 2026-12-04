---
type: spec
title: v1 consolidation — program
description: Umbrella spec for closing Rust Admin Starter v1 from the accepted corrective brief.
tags: [sdd, spec, v1, consolidation]
timestamp: 2026-12-02T04:10:00Z
topic: sdd
slug: v1-consolidation
status: approved-autopilot
branch: main
---

# Spec — v1 consolidation (program)

## Problema y por qué

El starter ya demuestra Laravel Rust, Studio Admin, perfiles y generadores, pero la auditoría del
2026-12-01 dejó brechas que impiden llamarlo v1: no existe un subsistema de sincronización upstream,
la CI falla en Windows y en el overlay Studio, componentes empresariales viven en un monolito, la
localización no cambia la interfaz, las skills propias son de 8 líneas y varias capacidades
(S3, Reverb, OAuth/2FA, Docker real, demostración OMP) solo están parcialmente verificadas.

## Coste de no construirlo

Cada evolución de Laravel Rust 0.x obliga a reauditar a mano; las adaptaciones locales se pierden o
se duplican; la CI roja permite regresiones; un starter que solo compila en Linux no es portable.
El coste es mantenimiento repetido y pérdida de confianza en la plantilla.

## La alternativa más barata

Seguir con la documentación actual y Renovate/Dependabot. Cubre dependencias convencionales, pero no
código incorporado, procedencia reproducible, conflictos con adaptaciones ni protección de archivos
propios.

## Objetivos

- Un manifiesto upstream legible por máquinas y un lock reproducible.
- Comandos `status`, `check`, `diff`, `plan`, `sync`, `verify` y `report`, no interactivos.
- Comparación de tres vías con conflictos explícitos y archivos propios intactos.
- CI portable y overlay Studio verificado.
- Componentes empresariales modulares y catálogo útil.
- Localización real EN/ES de la interfaz.
- Skills propias con conocimiento concreto y progressive disclosure.
- Evidencia reproducible; ninguna capacidad declarada sin ejecución observada.

## Fuera de alcance de este ciclo

- Un sistema propietario de actualización de aplicaciones generadas.
- Resolución automática de merges semánticos.
- Sustituir Laravel Rust, Cargo o npm.
- Introducir Next.js o TanStack Start como runtime.
- Facturación comercial, OAuth/2FA propios, S3/Reverb sin servicio real.
- Publicar, mergear o modificar el repositorio remoto sin autorización humana.

## Users & context

Mantenedores del starter, desarrolladores que generan aplicaciones y agentes que trabajan en el
dominio. El starter se mantiene en Linux; las aplicaciones generadas deben funcionar en Linux,
macOS y Windows.

## Qué podrá hacer el usuario

- Un mantenedor consulta el estado upstream, detecta versiones nuevas, compara revisiones, planifica,
  sincroniza en dry-run o aplica cambios seguros, verifica y genera un informe.
- Un desarrollador crea módulos de dominio con la CLI sin tocar el motor interno.
- Un usuario final cambia el idioma y ve la interfaz, fechas y números en ese idioma.

## Qué resultado obtiene

- `upstream check` informa del estado real de cada fuente; con el lock actual, Laravel Rust 0.1.4 y
  los commits fijados no tienen actualización publicada.
- `upstream sync --dry-run` no escribe nada; una aplicación real actualiza solo archivos seguros y
  conserva los adaptados.
- La CI de generación pasa en Linux, macOS y Windows para los perfiles declarados.
- La compilación TypeScript, el lint y el build pasan tras modularizar componentes e introducir i18n.

## Qué debe respetar

- La constitución (`02-DOCS/wiki/sdd/constitution.md`).
- Las aplicaciones generadas son Laravel Rust normales y no reciben el subsistema upstream.
- Los archivos propios y generados nunca se sobrescriben.
- Los lockfiles solo avanzan cuando la sincronización termina correctamente.
- Las licencias y la procedencia se conservan.
- Las puertas de calidad no se debilitan para obtener verde.

## Cómo lo demuestra

- Tests unitarios de fixtures locales para cada escenario upstream.
- Ejecuciones CLI reales contra el repositorio y contra una copia generada.
- `npm run check`, `npm run types:check` y `npm run build` en el árbol modificado.
- Simulación CRLF local para el fallo de Windows y `vp check --fix` sobre el overlay.
- Registro en `docs/verification/` y en `02-DOCS/wiki/sdd/progress/`.

## Behaviour

- El mantenedor inspecciona, planifica y sincroniza upstream sin perder adaptaciones.
- La CI verifica perfiles y el overlay Studio en la matriz soportada.
- Los componentes se importan desde módulos cohesivos con un barrel compatible.
- La selección de idioma cambia textos, fechas y números en la interfaz.
- Las skills describen comandos y límites verificados.
- La verificación distingue lo observado de lo pendiente.

## Criterios de aceptación

- AC1: el manifiesto, mappings, policies y lock existen, parsean y describen cada fuente con
  repositorio, revisión, licencia, integración y estrategia.
- AC2: `upstream status` y `upstream report` funcionan sin red y reflejan el lock.
- AC3: `upstream check` distingue sin cambios / actualización / error de red, sin escribir.
- AC4: `upstream diff` y `plan` clasifican añadido, eliminado, modificado, adaptado, propio y
  conflicto, y detectan cambio de licencia.
- AC5: `sync --dry-run` no escribe; `sync` aplica solo lo seguro, conserva adaptaciones, deja
  conflictos explícitos y no avanza el lock si no completó.
- AC6: reejecutar sync es idempotente; una interrupción restaura archivos y lock.
- AC7: los tests cubren los quince escenarios del encargo.
- AC8: una aplicación generada no contiene `upstream/` ni el comando.
- AC9: la CI portable deja de fallar por CRLF y el overlay pasa `vp check`.
- AC10: los componentes de `enterprise.tsx` se agrupan por responsabilidad conservando imports.
- AC11: EN/ES cambia textos reales, fechas y números; la selección persiste.
- AC12: las skills propias documentan convenciones, comandos verificados, ejemplos y aceptación.
- AC13: la verificación final distingue `verified`, `partial`, `pending` e `incompatible`, sin
  declarar la v1 completa si hay criterios obligatorios abiertos.

## Points to clarify

- **suposición tomada** — la sincronización de Studio Admin compara archivos adaptados y no intenta
  merges semánticos. *Base:* el encargo prohíbe afirmar que un merge textual resuelve adaptaciones.
- **suposición tomada** — OAuth/2FA/S3/Reverb se documentan como limitación si no hay servicio real.
  *Base:* el encargo prohíbe implementaciones criptográficas improvisadas y mocks como verificación.
- **decisión diferida** — demostración OMP con un módulo Supplier completo: se ejecutará si el
  entorno permite compilar; si no, se registra el bloqueo con evidencia.
- **área no formulable** — compatibilidad futura de Spatie cuando publique contra Laravel Rust 0.1.4.
