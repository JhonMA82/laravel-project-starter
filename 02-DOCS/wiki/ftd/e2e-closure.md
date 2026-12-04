---
author: Juan
branch: main
status: done
---
# Cierre de evidencia E2E

## Intent

Ejecutar las suites Playwright reales sobre aplicaciones generadas por `lps`, no solo compilar los templates. Cerrar la brecha declarada en el informe final: los specs existían, pero Chromium no se había lanzado en la pasada final.

## Scope

Incluye:

- Rust Studio Admin/SaaS generado con la CLI publicada.
- Go Studio Admin generado con la CLI.
- Evidencia observada de navegador, migraciones, login y flujos cubiertos por los specs.
- PostgreSQL E2E solo si hay un servidor local disponible; no se inventa una ejecución.

No incluye:

- Cambiar el diseño de los flujos cubiertos.
- Añadir specs nuevos salvo que un fallo real lo exija.
- Declarar compatibilidad macOS/Windows.

## Checklist

- [x] Rust Playwright E2E: `npm run test:e2e` en la app SaaS generada; 9 passed, 3 skipped por features no activas.
- [x] Go Playwright E2E: `npm run test:e2e` en la app Go generada; 7 passed. El runner faltaba y los specs de registro/reset/tokens API no correspondían al perfil Go; se alineó la suite con las capacidades implementadas.
- [x] PostgreSQL: **no ejecutado**. No hay servidor local; solo cliente `psql`, y el socket de Docker deniega el acceso. No se declara aprobado.
- [x] Evidencia en `docs/verification/final-report-2026-12-04.md` y `02-DOCS/wiki/sdd/progress/universal-creator.md`.
- [x] Commit del cierre.

## Evidence

Bug encontrado y corregido: `starter/access.go` `ShowUsers` solo aceptaba `users.manage`/`roles.manage`; el menú y el catálogo ya ofrecían `users.read`. El test E2E ahora verifica 403 antes del rol y 200 después.

Rust SaaS: `9 passed`, `3 skipped` (`otp`, `realtime`, `social-ui`). El fallo inicial era el navegador 1255 ausente; `npx playwright install chromium` lo instaló y la suite pasó.

Go: el `playwright.config.ts` apuntaba a `tools/e2e_server.py`, que no existía. Se añadió el runner (build Go, SQLite temporal, migraciones, admin, `serve`). Los specs de auto-registro/reset y tokens API eran copias de Rust y no correspondían al perfil Go; se retiraron de la suite Go y las ausencias se registran abajo.

Rust:
```text
9 passed
3 skipped: otp, realtime, social-ui (features no activas)
```

Go:
```text
7 passed
0 failed
```
Cobertura Go: rol/permisos, usuarios (invitación con contraseña temporal, asignación de rol, acceso 403→200 y revocación de sesión al desactivar), emisión/revocación de credenciales API en UI, login anónimo, preferencias, visual desktop/tablet/mobile. El E2E destapó y corrigió que `ShowUsers` ignoraba `users.read`; ahora el permiso de lectura concede acceso sin `users.manage`. No cubre auto-registro ni verificación/reset por email porque el perfil Go no los implementa; el endpoint `/api/v1/documents` autenticado por token tampoco existe, aunque la UI de tokens y documentos sí está cubierta por la prueba de emisión/revocación.

PostgreSQL:
```text
No ejecutado: no hay servidor local (pg_isready sin respuesta) y Docker deniega el socket.
```

## Next

Commit del cierre. PostgreSQL queda como deuda explícita; no se declara compatibilidad ejecutada.
