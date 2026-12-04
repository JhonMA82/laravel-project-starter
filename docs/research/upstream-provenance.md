# Procedencia de upstream

Registro de fuentes inspeccionadas durante la auditoría del 1 de diciembre de 2026 en México. Los commits de esta tabla fijan las fuentes consultadas. Las versiones efectivamente resueltas se comprueban en los lockfiles y la procedencia del código integrado debe identificar su archivo de origen.

| Repositorio | Referencia inspeccionada | Licencia | Uso previsto y archivos examinados |
| --- | --- | --- | --- |
| [inertiajs/inertia](https://github.com/inertiajs/inertia/commit/5d892c6bfb02852ca18aaf986a9ef9798ce59ad2) | `5d892c6bfb02852ca18aaf986a9ef9798ce59ad2`, release 3.11.0 | MIT | Adaptador React como dependencia de registro. Se leyó `packages/react/package.json`. |
| [shadcn-ui/ui](https://github.com/shadcn-ui/ui/commit/c1ead5c92572ce6e95dc7bb3221feaf2b3aa59a7) | `c1ead5c92572ce6e95dc7bb3221feaf2b3aa59a7` | MIT | Registry como referencia. La procedencia específica de los componentes incorporados se registra en el inventario de Studio Admin. |
| [laravel/react-starter-kit](https://github.com/laravel/react-starter-kit/commit/50a9f6c1011183b6a005eda47625f910ea99fb80) | `50a9f6c1011183b6a005eda47625f910ea99fb80` | MIT | Referencia de composición. Se leyeron `package.json`, `resources/js/components/app-sidebar.tsx`, `resources/js/layouts/app/app-sidebar-layout.tsx` y `resources/js/pages/auth/login.tsx`. |
| [infinitered/ignite](https://github.com/infinitered/ignite/commit/9433d3e7d532b8b2902f5108ae9e42d0255c1338) | `9433d3e7d532b8b2902f5108ae9e42d0255c1338` | MIT | Referencia de scaffolding y empaquetado. Se leyó `package.json`. |
| [filamentphp/filament](https://github.com/filamentphp/filament/commit/de3ca0c5d113c3a3ef1307405c16129506a8892a) | `de3ca0c5d113c3a3ef1307405c16129506a8892a` en la rama 4.x y documentación de recursos 5.x | MIT | Referencia conceptual para recursos administrativos. Se leyó `composer.json`. |
| [TanStack/table](https://github.com/TanStack/table/commit/6d48b56fa6391526b9e38214e13b46e90d5e9501) | `6d48b56fa6391526b9e38214e13b46e90d5e9501` | MIT | Tabla headless vía paquete de registro. Se leyó `packages/react-table/package.json`. |
| [colinhacks/zod](https://github.com/colinhacks/zod/commit/d40c329910436e528d3c26cb1b9179e05abebf05) | `d40c329910436e528d3c26cb1b9179e05abebf05` | MIT | Evaluado para validación de frontend. Se leyó `packages/zod/package.json`. |
| [microsoft/playwright](https://github.com/microsoft/playwright/commit/15cd1b89e8b6367ebd94b1a3312142366a8c2b0c) | `15cd1b89e8b6367ebd94b1a3312142366a8c2b0c` y release 1.65.1 | Apache-2.0 | Runner de E2E y capturas. Se leyó `packages/playwright-test/package.json` y notas de release. |
| [Aleph-Alpha/ts-rs](https://github.com/Aleph-Alpha/ts-rs/commit/dccb86b4443260fbd900466115740fbb5c50ddbe) | `dccb86b4443260fbd900466115740fbb5c50ddbe` | MIT | Evaluado para exportación de contratos Rust. Se leyó `ts-rs/Cargo.toml`. El identificador `ts-rs/ts-rs` del encargo devolvió 404 en el conector. |
| [spatie/laravel-permission-rust](https://github.com/spatie/laravel-permission-rust/commit/7e15ecef003882e5ef9d4a9dcebd918a68c41de6) | `7e15ecef003882e5ef9d4a9dcebd918a68c41de6` | MIT | Auditoría de permisos y equipos. Se leyeron `src/schema.rs`, `src/scopes.rs`, `src/config.rs`, `src/lib.rs`, `README.md` y el manifest. |
| [spatie/laravel-activitylog-rust](https://github.com/spatie/laravel-activitylog-rust/commit/74f7c51d877a1770f5a5b77a429bed64cdbf6ef9) | `74f7c51d877a1770f5a5b77a429bed64cdbf6ef9` | MIT | Auditoría de actividad y observers. Se leyeron `src/lib.rs`, manifest y documentación. |
| [spatie/laravel-medialibrary-rust](https://github.com/spatie/laravel-medialibrary-rust/commit/516bcb583018753689a8c5a0bebf2f654fae0aee) | `516bcb583018753689a8c5a0bebf2f654fae0aee` | MIT | Auditoría de archivos y conversiones. Se leyó el manifest y la documentación. |
| [spatie/laravel-query-builder-rust](https://github.com/spatie/laravel-query-builder-rust/commit/2fe428ae3b8dd8ce240a4d499e7b3e1fc6014ea5) | `2fe428ae3b8dd8ce240a4d499e7b3e1fc6014ea5` | MIT | Auditoría de filtrado. Se leyó el manifest y la documentación. |

El informe del framework identifica la revisión del starter oficial y el inventario de Studio Admin conserva las revisiones de ambas variantes y su cobertura de pantallas. La [matriz de dependencias](dependency-matrix.md) contiene los manifiestos y capacidades del resto de los ports de Spatie evaluados.

En una actualización, resolver las versiones en una rama de trabajo, cotejar licencias y cambios de API y conservar los lockfiles revisados. Cuando haya fuentes copiadas, registrar ruta upstream, destino local, revisión, licencia y modificaciones. Conservar los avisos de la revisión copiada y verificar la generación y ejecución autónoma antes de promover los cambios.

## Código integrado

| Fuente fijada | Archivos o dependencias reutilizados | Adaptación |
| --- | --- | --- |
| laravel/rust · af5a71e6cc376e17101377af2498388d3012c1b6 | Bootstrap, layouts de archivos Cargo/Vite, migraciones nativas, modelo User, vistas y siete skills oficiales | Se añadieron módulos y middleware a los puntos oficiales. Se retiró la portada de ejemplo y su pila gráfica |
| laravel/rust-framework · 1bd3cdf1129c093b0c19042d5a5ebd4f16b4a610 | Crate publicada laravel-rust =0.1.4 y crates nativas fijadas en Cargo.lock | Uso mediante APIs públicas y features, sin bifurcación del framework |
| arhamkhnz/next-shadcn-admin-dashboard · 57dba9d48237ea104a929942b98fbe9a199e6cdc | Primitives, presets, fuentes y ejemplos auditados en studio-admin-inventory.md. MIT conservada en la plantilla y en el overlay | Vite, rutas Laravel Rust, enlaces Inertia, temas locales y pantallas de ejemplos separadas |
| inertiajs/inertia y inertiajs/inertia-laravel-rust | React y Vite 3.8.0, servidor 0.1.1 | Adaptadores nativos. La consulta del HEAD 3.11.0 solo documenta la evaluación de upstream |
| microsoft/playwright | Playwright Test 1.65.2 | Pruebas contra servidor, worker, migraciones y Chromium reales |

TanStack Start fue una referencia de equivalencia. TanStack Table, Zod y otros paquetes visuales están presentes donde los ejemplos adaptados los usan. Ignite, Filament, los ports Spatie y el starter Laravel PHP son referencias de diseño o análisis. La versión instalada de cada dependencia y su integridad quedan en los lockfiles.


## Laravel Go y Spatie (4 de diciembre de 2026)

| Fuente | Referencia | Licencia | Uso |
| --- | --- | --- | --- |
| laravel/go | `go.laravel.com v0.2.0` | MIT | Framework del backend Go |
| laravel/rust | rama 0.x, esqueleto oficial 0.2.0; commit `af5a71e6cc376e17101377af2498388d3012c1b6` para el árbol 0.1.4 | MIT | Clean Rust y comparación de versiones |
| Laravel CLI | 0.5.0, binario oficial Linux x64 | MIT | Generación del esqueleto Go y comparación del Rust |
| spatie/laravel-permission-go | `v0.1.3` | MIT | Auditoría; no adoptado |
| spatie/laravel-permission-rust | `v0.1.3` | MIT | Auditoría; no adoptado |
| spatie/laravel-activitylog-go | `v0.1.2` | MIT | Auditoría; requiere Laravel Go 0.1.0 |
| spatie/laravel-activitylog-rust | `v0.2.2` | MIT | Auditoría; rango compatible |
| spatie/laravel-medialibrary-go | `v0.1.1` | MIT | Auditoría; requiere Laravel Go 0.1.0 |
| spatie/laravel-medialibrary-rust | `v0.1.6` | MIT | Auditoría; rango compatible |

Los árboles `templates/_go/clean` y `templates/_go/studio` se derivaron del esqueleto oficial y del trabajo de Studio Admin del starter. Las modificaciones locales están descritas en `docs/research/existing-starter-audit.md` y en los propios `AGENTS.md`.
