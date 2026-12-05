# Auditoría del starter existente

Corte: 2026-12-04. Repositorio `JhonMA82/laravel-project-starter`, HEAD `afbd5305b238da9856193d1a4682a4375d04dbe3`, rama `main`, licencia MIT.

## Qué existe

| Área | Evidencia | Estado |
| --- | --- | --- |
| Starter Laravel Rust | `templates/rust/studio/` (218 archivos), `Cargo.lock`, `laravel-rust =0.1.4` | Completo y verificado en el entorno Linux |
| Studio Admin | 76 archivos TS/TSX, AppShell, dashboards, tablas, formularios, temas, 63 primitivas | Completo; 508 KB de frontend |
| Capacidades Rust | `src/starter/*.rs` (5.443 líneas): cuenta, acceso, auditoría, documentos, notificaciones, preferencias, API, tenancy, enterprise, customers | Implementadas |
| Generador | `templates/rust/studio/tools/starter.py` (1.285 líneas) para recursos, módulos, dashboards y permisos | Funcional; depende de Python 3.11+ |
| Perfiles | Admin, SaaS, Enterprise; `--customers`, `--examples`, `--docker` | Configuración por features de Cargo |
| Pruebas | `cargo test`, Playwright (`tests/e2e`), CI Linux/Windows/macOS | Verificadas en Linux; CI declara las tres plataformas |
| Mantenimiento upstream | `tools/upstream/*.py`, `upstream/*.lock`, workflows de monitorización | Funcional; también Python |
| Skills | 20 skills en `templates/rust/studio/.agents/skills` | Orientadas a Laravel Rust |

## Brechas frente al encargo

1. **Solo Rust.** No hay creación de Laravel Go; el nombre y la CLI `lps` no existen.
2. **Python obligatorio** para crear y para generar recursos/módulos.
3. **Rust 0.1.4** mientras el esqueleto oficial ya publica 0.2.0.
4. **Spatie Permission adoptado** en Go y Rust; auditoría y documentos siguen siendo implementación propia verificada. Los demás ports oficiales se auditaron pero no se adoptaron.
5. **Sin catálogo de compatibilidad** legible por una CLI: las reglas viven en el generador y en la documentación.
6. **Sin manifiesto de plantilla a nivel de app** más allá de `starter.json`; no hay hash de archivos gestionados.
7. **CI no cubre Laravel Go** ni la CLI Go.

## Activos que se conservan

- El árbol Rust completo, su `Cargo.lock`, sus migraciones, Studio Admin, pruebas, licencias y skills.
- El generador se conserva como herramienta Rust mientras se planifica su port nativo; no se usa como requisito para `lps`.
- El historial Git se conserva: la plantilla se movió a `templates/rust/studio` con `git mv`.
