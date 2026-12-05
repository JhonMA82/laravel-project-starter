> Superseded by [compatibility-matrix.md](compatibility-matrix.md), which reflects the universal Go/Rust catalog. The Rust-only notes below are kept for historical context.

# Compatibilidad de la base técnica

## Resolución exacta de la plantilla oficial

| Dependencia | Versión en el lock del scaffolding oficial | Verificación |
| --- | --- | --- |
| Rust | 1.99.0 | Versión instalada y utilizada por la CLI. El manifiesto oficial exige 1.99 |
| Laravel CLI | 0.3.0 | Binario oficial Linux x64 y `laravel new --help` ejecutados |
| Laravel Rust | 0.2.0 | Artefacto de publicación y lock de Cargo de la aplicación oficial |
| Node | 24.22.3 | `package.json` admite `^22.18.0 \|\| ^24.11.0 \|\| >=26.0.0` |
| npm | 11.19.1 | Usado en la ejecución del esqueleto |
| React y React DOM | 19.3.0 | Lock oficial, build válido |
| Inertia React, Vite y servidor | 3.8.0 / 3.8.0 / 0.1.1 | Locks frontend y Rust |
| Tailwind CSS y plugin Vite | 4.3.3 | Lock y compilación de estilos |
| TypeScript | 5.9.3 | `tsc --noEmit` pasa en la base |
| Vite Plus | 1.8.0 | `vp check` y `vp build` pasan en la base |
| Vite Plus Core, instalado como `vite` | 8.3.8001 | Alias npm y override oficiales, sin segunda instalación de Vite |

La verificación anterior corresponde al esqueleto oficial. La compatibilidad de extensiones debe comprobarse con los locks y pruebas de cada aplicación generada.

## Adaptación Inertia

- La aplicación oficial usa `createInertiaApp({ serverHead: true })` y `@inertiajs/vite` para encontrar páginas bajo `resources/js/pages`. Los handlers producen `inertia::render("Grupo/Página", props! { ... })`.
- La vista raíz se gestiona con el plugin de activos oficial y el backend Rust controla rutas, redirects y restricciones. Los enlaces y los intercambios de props se migran a `Link`, `router` y formularios de Inertia.
- En el producto, el backend debe enviar DTOs dedicados y un conjunto limitado de capacidades. Las solicitudes y sus formularios se validan mediante el framework.
- shadcn/ui distribuye componentes que viven en la aplicación. Conviene preservar las primitivas, adaptar los tokens CSS de Studio Admin a Tailwind 4 y eliminar las dependencias que exijan APIs de Next App Router o TanStack Router. Cada componente importado necesita comprobar sus dependencias, licencia y origen.
- La referencia Laravel PHP confirma que Inertia, React 19, Vite y componentes shadcn pueden compartir frontend. Los adaptadores PHP, Fortify y Wayfinder no certifican equivalencia de APIs para Laravel Rust.

## Base de datos y entornos

- PostgreSQL es la opción original con la característica `database-postgres`. SQLite se selecciona mediante `database-sqlite`, `DB_CONNECTION=sqlite` y `DATABASE_URL=sqlite://storage/app/database.sqlite?mode=rwc`. Deben probarse por separado las migraciones y la concurrencia.
- No se requieren Redis ni SQS para un perfil con sesión, caché y colas de base de datos. El esqueleto los compila con las características opcionales por defecto. Se pueden reducir según las opciones de despliegue después de validar el lock y los workers.
- Para desarrollo nativo, `laravel dev` ejecuta web, cola y Vite en paralelo. El frontend de producción se construye con `npm run build` y el backend puede ejecutarse vía binario Rust. PostgreSQL, Redis/Valkey y servicios externos se configuran fuera del build.
- La plataforma local comprobada es Linux x86-64. Los sistemas Windows y macOS requieren pruebas de CI. El paquete oficial incluye la referencia de instalación para PowerShell y entornos Unix.

[Guía de Inertia](https://laravel.com/rust/docs/inertia) · [Vite del esqueleto oficial](https://github.com/laravel/rust/blob/af5a71e6cc376e17101377af2498388d3012c1b6/vite.config.ts) · [Configuración de base de datos](https://laravel.com/rust/docs/database)
