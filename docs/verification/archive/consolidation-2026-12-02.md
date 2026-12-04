# Consolidación v1 — 2026-12-02

Entorno de esta ejecución: Linux x86-64, Python 3.14.10, Node 26.13.1, npm 12.2.3,
Rust 1.100.1 (el proyecto fija 1.99.0), Git 2.x, Docker 29.10.1. HEAD inicial
`a3e7f6727a32475339eabce8cd8fe9b4e5b7b652`.

## Baseline

- CI run `46800731930`: 5/7 jobs verdes. Fallan `portable (windows-latest, admin)` y
  `portable (ubuntu-latest, enterprise, --examples)` por `vp check`.
- Causa de Windows: checkout con CRLF; `vp check` formatea LF y reporta 84 archivos.
  Simulación local: un árbol convertido a CRLF falla; un clon con `core.autocrlf=true` y
  `.gitattributes` conserva LF.
- Causa del overlay: cuatro `data.json` con indentación de 2 espacios frente a `tabWidth: 4`.
- Laravel Rust 0.1.4 es la última versión publicada en crates.io; skeleton `0.x` y framework
  `0.x` no se movieron desde la auditoría. Studio Admin `main` sigue en `57dba9d…`.
- `@inertiajs/react` 3.11.0 está publicado; el starter sigue el lock del skeleton (3.8.0), por lo
  que aparece como actualización manual, no como sincronización automática.

## Cambios verificados

| Área | Evidencia |
| --- | --- |
| Subsistema upstream | `python -m unittest discover -s tests/upstream -v` → 55 pruebas OK |
| Manifiesto/lock | `python starter.py upstream status` y `--json` parsean 7 fuentes |
| Detección | `upstream check` → skeleton/Studio/framework sin cambios; Inertia React 3.11.0 como `update`; Spatie `incompatible` |
| Plan | `upstream plan` → 0 conflictos, 0 bloqueos, 3 manuales, 2 referencias |
| Dry-run | `upstream sync --dry-run` → no escribe; imprime cambios seguros/preservados |
| Informe | `upstream report --offline --output …` → Markdown con fuentes y plan |
| Verificación upstream | `upstream verify --group tests` → tests + `npm run check` verdes |
| CI overlay | Aplicación enterprise con `--examples`: `vp check` 360 archivos, typecheck y build correctos |
| CRLF | `.gitattributes` en raíz y plantilla; clon simulado con autocrlf conserva LF |
| Componentes | `enterprise.tsx` es un barrel; módulos por responsabilidad; `vp check` base 98 archivos |
| i18n | EN/ES en shell, autenticación, preferencias, dashboard, usuarios, roles y organizaciones; `Intl` para fechas/números; selector persiste vía PATCH |
| Skills | 14 skills propias ampliadas; `upstream-maintenance` exclusiva del repositorio generador |
| Seguridad | Prueba E2E añadida para lectura cruzada de Customer por id directo |
| Documentación | `docs/upstream/`, este informe, matriz y CHANGELOG |
| Dependencias npm | `npm audit` en base y overlay: 0 vulnerabilidades |
| Generación integrada | `tools/verify_generated.py --profile admin --database sqlite --no-customers` → cargo fmt/clippy/test (10 pruebas), build, `npm ci`, check, types, build; generó módulo Procurement, Supplier y dashboard |
| E2E admin | `--browser` → 10/10 Playwright (acceso, API, cuenta, archivos, cambio de idioma sin navegar, recurso generado, visual desktop/tablet/mobile) |
| E2E SaaS + Customers | `--profile saas --database sqlite --browser` → 14/14 Playwright; incluye cambio de idioma, aislamiento de Customer por id y listas por organización |

## Comandos reproducibles

```sh
python -m unittest discover -s tests/upstream -v
python starter.py upstream check
python starter.py upstream plan
python starter.py upstream sync --dry-run
python starter.py upstream report --offline --output upstream/reports/upstream-report.md
python starter.py upstream verify --group tests
npm run check --prefix templates/base
python starter.py new "Smoke" --identifier smoke --profile enterprise --database sqlite \
  --examples --no-tenancy --locale en --target /tmp/smoke
```

## Pendiente / no verificado en esta ejecución

- GitHub Actions run `46823024585` sobre `e9f7159`: **8/8 jobs verdes** (Linux admin/enterprise, macOS, Windows, SaaS, dependencias, upstream y contenedor). El fallo de Windows se aisló a SQLx `InvalidPort` al construir una URL absoluta con backslashes; la corrección usa una ruta absoluta con `/`.
- `cargo fmt/clippy/test` locales: ejecutados dentro de la verificación integrada de la aplicación
  generada (admin, SQLite); verdes. La plantilla base no se compiló por separado.
- `cargo audit` local no disponible; el job `dependencies` del run inicial de CI fue verde y no se
  modificaron dependencias Rust.
- Suite Playwright completa y PostgreSQL descartable: no ejecutadas aquí.
- Docker build/run: intentado; el daemon no está activo y el usuario no tiene `sudo` sin
  contraseña. No se declara verificado. S3-compatible local, Soketi/Pusher, OAuth con fake del framework, 2FA por correo y demo OMP de
  Supplier quedaron verificados; los proveedores reales y despliegues Reverb/MinIO de producción
  siguen pendientes. Evidencia: `docs/verification/integrations-2026-12-02.md`.
- Traducción pixel-perfect de cada pantalla generada y de etiquetas de recursos dinámicos:
  cobertura parcial declarada; infraestructura y superficies principales funcionan.

## Matriz de aceptación

| Criterio | Estado | Evidencia o límite |
| --- | --- | --- |
| Upstream: manifiesto, lock, check, diff, plan, sync, verify, report | verified | 55 tests + comandos reales |
| Preservación de adaptaciones y archivos propios | verified | tests de comparación y apply |
| Sincronización Studio Admin | partial | componentes/estilos mapeados; galería manual |
| CI Linux/overlay | verified local | `vp check`/types/build del árbol generado; E2E admin y SaaS verdes |
| CI Windows | verified | run `46823024585`: `.gitattributes` y DB de test absoluta con `/`; job Windows verde |
| Componentes empresariales modulares | verified | `vp check` 98 archivos base |
| i18n EN/ES | verified en superficies estáticas | 273 claves `t()` resueltas; shell, auth, admin, tenant, empresa, auditoría, documentos, recursos; mensajes de estado y validación traducidos en render; datos del usuario sin traducir |
| Demo OMP Supplier | verified | app SaaS/SQLite fuera del repo; workspace, contactos, documentos, acción de estado, auditoría, permisos; Rust + E2E 1/1 |
| Skills propias | verified | 14 archivos ampliados + skill upstream |
| Seguridad multi-tenant | verified en flujo Customer | E2E SaaS: lectura cruzada por id, listas y detalle por organización; matriz exhaustiva por recurso pendiente |
| Revisión adversarial | pass tras correcciones | 3 lentes; symlink, lock corrupto, bloqueo de licencia, dry-run/apply, idempotencia, interrupciones, grupos, claves i18n y redirección de idioma corregidos con tests |
| Docker | verified en CI | job `container` verde en `46823024585`; build y health check en GitHub Actions. Local bloqueado por daemon |
| macOS / Windows / OMP demo | pending | re-ejecución CI y demostración no ejecutadas |
