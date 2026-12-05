---
author: Juan José
branch: main
status: done
---
# Generadores nativos Go: módulo y dashboard

## Intent

El encargo exige `make:module` y `make:dashboard` junto a `make:page` y `make:resource`, y el informe final los registra como la brecha pendiente del backend Go (Q6). Sin ellos, agrupar recursos bajo un módulo o crear un dashboard adicional obliga a escribir a mano ruta, handler, permiso, navegación y página, que es justo lo que el generador debe evitar.

## Scope

Incluye:

- `starter:make-module <Name>`: página de aterrizaje `/<module>`, handler `Show<Name>`, entrada de navegación, permiso `modules.<module>.view` y test de feature.
- `starter:make-dashboard <Name> --tables a,b:<column>,c:global`: página `/dashboards/<kebab>` con `DashboardGrid`/`StatsCard` alimentada por conteos reales de esas tablas; permiso `dashboards.<kebab>.view`, navegación y test.
- `--tenant-column` como valor por defecto y `tabla:<columna>`/`tabla:global` por entrada: los conteos acotados usan `TenantID(r)`; en perfil `saas`/`enterprise` toda tabla debe declarar alcance o `:global`, porque un conteo sin alcance filtra volumen entre organizaciones.
- `--dry-run`/`--force` en ambos, registro compartido de permisos generados, skill `studio-admin-generators` y documentación actualizadas.

No incluye:

- `make:menu`, `make:notification`, `make:table`, `make:form` (fuera de este corte).
- Modificar los generadores de Rust ni el runtime de las apps generadas.
- Cambiar el contrato de `make:page`/`make:resource`.

## Checklist

- [x] `go build ./...` y `go test ./...` verdes en el creador.
- [x] App Go Studio generada compila con los comandos nuevos: `go build ./...`.
- [x] `starter:make-module Procurement` crea handler, página, ruta, navegación y permiso; `go test ./tests/feature` verde y `/procurement` responde 200 como admin (test generado).
- [x] `starter:make-dashboard Operations --tables users:global,starter_documents:organization_id` genera el handler con conteos acotados; test generado verde.
- [x] En un perfil saas, `starter:make-dashboard Operations --tables users` sin `--tenant-column` falla con el motivo y no escribe archivos.
- [x] `npm run types:check` y `npm run build` verdes en la app generada.
- [x] `rsc risk` sobre el diff → tier 1, 1 reviewer, sin aprobación humana requerida; revisión de un reviewer en tres rondas (ronda 3: los tres hallazgos resueltos, sin regresiones).

## Evidence

- Creador: `go build ./...` + `go test ./...` → verdes.
- App saas generada (`/tmp/lps-verify-n9X3zr/go-admin`, `starter.json.profile = saas`):
  - `starter:make-module Procurement --force` y `starter:make-dashboard Operations --tables users:global,starter_documents:organization_id --force` crean handler, página, ruta, navegación, permiso y test.
  - `go test ./... -count=1` → `ok app/tests/feature`; los tests generados afirman componente, etiqueta, 403 de un usuario sin permiso y el valor del primer metric contra `db.Table(...).Count`. En perfil tenant-aware el test toma el tenant que reporta la propia página (`_starter.tenant.id`); en perfil admin conserva `starter.TenantID(client.Context())` (0, sin middleware).
  - `gofmt -l starter routes tests` → sin salida tras módulo/dashboard; tras generar el recurso queda `starter/suppliers.go` (desalineación preexistente de `db.Values` en `make:resource`, ver abajo).
  - `npm run types:check` + `npm run build` → verdes con las páginas en el manifiesto Vite.
  - Perfil saas sin alcance: `starter:make-dashboard Operations --tables users` → `profile "saas" is tenant-aware: scope "users" with users:<column> or mark it users:global...`; no escribe.
- App admin recién generada desde las plantillas embebidas (`lps new ... --backend go --template studio-admin --profile admin --yes --non-interactive`): `commands/` incluye los ficheros nuevos; tras `go mod tidy` (paso preexistente de `setup`), `go build ./...` verde y `go vet ./...` verde con un dashboard sin alcance. `starter:make-dashboard Docs --tables starter_documents:organization_id` → test generado verde con `TenantID` 0 (sin tenancy).
- `--dry-run` en app limpia: imprime el plan; el mensaje del comando es `dry run: no files were written` y el fichero no existe antes de la ejecución real (comprobado con `test ! -e starter/...`).
- Colisiones: `make-page Report` + `make-page Reports` deja `/report` y `/reports` y compila; `make-module Invitation` (handler `ShowInvitation` ya enrutado) → `starter.ShowInvitation) is already routed; choose another name`; fichero existente en `--dry-run` → `starter/operations.go already exists; pass --force to overwrite`.
- Revisión tier 1 (ronda 1): CHANGES REQUESTED por (1) colisión de rutas por prefijo, (2) tests generados sin valor ni 403, (3) indentación del bloque de navegación, (4) `documents` inexistente en ayudas/ejemplos, (5) evidencia desfasada, (6) escritura antes de validar anclas. Corregidos 1–6; la ronda 2 dio por resueltos 1, 3, 4, 5 y 6, y reabrió el 2 por el tenant esperado.
- Revisión tier 1 (ronda 2, delta de los fixes): CHANGES REQUESTED por (1) el test del dashboard esperaba el conteo con `TenantID` 0 (el contexto del test no pasa por `TenantMiddleware`) y fallaba sobre una tabla acotada con filas, (2) `make-module` usaba prefijo kebab mientras `make-resource --module` usa snake, (3) el nav del dashboard usaba el icono `chart`, inexistente. Corregidos los tres en `make_dashboard.go` y `make_module.go`.
- Verificación de los fixes en la app saas: `starter:make-dashboard Members --tables starter_memberships:organization_id` → test generado verde (el caso que fallaba); `starter:make-module HumanResources` → `/human_resources`; `starter:make-resource Supplier --module human_resources` → `/human_resources/suppliers`; rutas anidadas; `go test ./tests/feature -count=1` verde; `go vet ./...` verde; `gofmt -l` limpio salvo `starter/suppliers.go`, desalineación preexistente de `db.Values` en `make:resource` (template intacto en este corte).
- Revisión tier 1 (ronda 3, confirmación): los tres hallazgos RESUELTOS (`make_dashboard.go:72,92,252-262`, `make_module.go:51`, `make_dashboard.go:120`), sin regresiones. `rsc risk` → tier 1, 1 reviewer.

Limitación declarada: el test generado del dashboard prueba el valor y el 403, y el handler acota con `TenantID(r)`; no crea una fila de otra organización porque el generador no conoce el esquema de tablas arbitrarias. El aislamiento entre organizaciones sigue cubierto por `tests/feature/tenancy_test.go` para las tablas del template.
## Next

Corte cerrado en `main` el 2026-12-04: `rsc risk` tier 1, tres rondas de review (ronda 3: hallazgos resueltos, sin regresiones). Deuda ajena a este corte: alineación `db.Values` de `make:resource` (gofmt) y cobertura MySQL/Windows/macOS.
