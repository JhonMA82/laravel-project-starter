# Inventario de Studio Admin

Corte de auditoría del 1 de diciembre de 2026. Se consultaron ambos repositorios y se inspeccionaron clones Git de los mismos commits. Las versiones con `^` son requisitos de los manifiestos upstream. Las versiones resueltas se fijan en los lockfiles de cada variante.

| Variante | Revisión auditada | Versión del manifiesto | Aviso MIT | Archivos versionados |
|---|---|---|---|---:|
| Next.js | [`57dba9d48237ea104a929942b98fbe9a199e6cdc`](https://github.com/arhamkhnz/next-shadcn-admin-dashboard/tree/57dba9d48237ea104a929942b98fbe9a199e6cdc) | 2.2.0 | Mohammed Arham Khan, 2024 | 379 |
| TanStack Start | [`868b59e5bab6beec29c7a5841261099250cd5604`](https://github.com/arhamkhnz/tanstack-shadcn-admin-dashboard/tree/868b59e5bab6beec29c7a5841261099250cd5604) | Sin campo `version` | Mohammed Arham Khan, 2026 | 375 |

Los dos commits son actualizaciones de dependencias del 29 de noviembre de 2026. Next.js es la fuente visual principal. El repositorio TanStack Start tiene menor historial (147 commits visibles frente a 811 de Next.js en el momento de consulta) y ofrece una segunda implementación de rutas, Vite y preferencias sin `next/font`. Los archivos `components.json` fijan `radix-nova`, RSC activo, en Next.js y `base-nova`, RSC desactivado, en TanStack. El mismo nombre de componente en ambas variantes no garantiza una API compatible.

## Pantallas auditadas

La tabla describe pantallas o rutas disponibles en upstream. El destino es la decisión de migración de la auditoría y no indica que la funcionalidad ya esté implementada. Los archivos auxiliares se cuentan por directorio de ruta e incluyen su entrada.

| Pantalla o ruta | Next.js | TanStack Start | Destino en el starter |
|---|---:|---:|---|
| `/dashboard/default` | 8 | 8 | Adaptada de upstream. Dashboard funcional con indicadores de aplicación. |
| `/dashboard/analytics` | 7 | 7 | Adaptada de upstream. Galería opcional. |
| `/dashboard/crm` | 8 | 8 | Adaptada de upstream. Galería opcional y patrones para Customers. |
| `/dashboard/finance` | 9 | 9 | Adaptada de upstream. Galería opcional. |
| `/dashboard/productivity` | 10 | 10 | Adaptada de upstream. Galería opcional. |
| `/dashboard/ecommerce` | 12 | 12 | Adaptada de upstream. Galería opcional. |
| `/dashboard/academy` | 6 | 6 | Adaptada de upstream. Galería opcional. |
| `/dashboard/logistics` | 6 | 6 | Adaptada de upstream. Galería opcional. |
| `/dashboard/infrastructure` | 4 | 4 | Adaptada de upstream. Galería opcional. |
| `/dashboard/file-manager` | 7 | 7 | Adaptada de upstream. Archivos privados con backend real. |
| `/dashboard/patient-monitoring` | 12 | 12 | Adaptada de upstream. Galería opcional. |
| `/dashboard/crypto` | 9 | 9 | Adaptada de upstream. Galería opcional. |
| `/dashboard/hr` | 8 | 8 | Adaptada de upstream. Galería opcional. |
| `/dashboard/products` | 8 | 8 | Adaptada de upstream. Galería opcional. |
| `/dashboard/chat` | 1 | 1 | Adaptada de upstream. Galería opcional, con variante de pantalla completa. |
| `/dashboard/mail` | 1 | 1 | Adaptada de upstream. Galería opcional, con variante de pantalla completa. |
| `/dashboard/profile` | 9 | 9 | Adaptada de upstream. Perfil y preferencias persistentes. |
| `/dashboard/users` | 5 | 5 | Adaptada de upstream. Administración de usuarios. |
| `/dashboard/roles` | 5 | 5 | Adaptada de upstream. RBAC y administración de roles. |
| `/dashboard/kanban` | 15 | 15 | Adaptada de upstream. Galería opcional. |
| `/dashboard/tasks` | 7 | 7 | Adaptada de upstream. Galería opcional. |
| `/dashboard/invoice` | 12 | 12 | Adaptada de upstream. Galería opcional. Planes y suscripciones no implican cobros. |
| `/dashboard/calendar` | 3 | 3 | Adaptada de upstream. Galería opcional. |
| `/dashboard/coming-soon` | 1 | 1 | Adaptada de upstream. Estado de referencia para la galería. |
| `/dashboard/default-v1` | 7 | 7 | Adaptada de upstream. Variante anterior en galería. |
| `/dashboard/analytics-v1` | 6 | 6 | Adaptada de upstream. Variante anterior en galería. |
| `/dashboard/crm-v1` | 8 | 8 | Adaptada de upstream. Variante anterior en galería. |
| `/dashboard/finance-v1` | 9 | 9 | Adaptada de upstream. Variante anterior en galería. |

| Ruta o layout adicional | Next.js | TanStack Start | Destino en el starter |
|---|---|---|---|
| `/` | Landing de Studio Admin | Redirección al dashboard | Entrada definida por Laravel Rust. |
| `/dashboard` | Redirección | Redirección | Entrada al dashboard permitida por Laravel Rust. |
| `/chat` y `/mail` | Rutas y layouts independientes | Rutas independientes con envoltorio de presentación | Adaptadas para la galería opcional. |
| `/auth/v1/login` y `/auth/v1/register` | Pantallas simples | Pantallas simples | Adaptadas y conectadas al acceso oficial. |
| `/auth/v2/login` y `/auth/v2/register` | Layout compartido | Ruta padre con layout compartido | Segundo layout de autenticación con el mismo contrato de servidor. |
| `/unauthorized` | Pantalla explícita | Pantalla explícita | Vista 403 con autorización del servidor. |
| 404 raíz y bajo dashboard | `not-found.tsx` y ruta catch-all que llama a `notFound()` | `notFoundComponent` raíz y ruta `$.tsx` de dashboard | Adaptación a las respuestas 404 de Laravel Rust. |
| Error no controlado | Límite de error predeterminado del runtime Next.js | `RootError` explícito en la raíz | Estado de error de la aplicación. |
| Layout de dashboard | `layout.tsx` con acceso a cookies y preferencias | `route.tsx` con carga de preferencias y `Outlet` | Shell Inertia con preferencias del usuario. |
| Layout adicional para dashboards legacy | `(legacy)/layout.tsx` | Colocación mediante rutas legacy y layout padre compartido | Presentación de ejemplos en el catálogo opcional. |

Healthcare Dashboard, POS, Restaurant y Hotel aparecen en ambos README como planeados. Patient Monitoring sí tiene ruta y archivos propios. Reset de contraseña, verificación de correo y sesiones no cuentan con páginas de upstream en el árbol auditado. Las pantallas de acceso usan formularios de demostración, incluso un toast que imprime los valores enviados. Se adaptan la presentación y los estados visuales y se sustituye el manejador completo por el flujo de Laravel Rust. Usuarios y roles pasan datos importados de archivos locales a sus vistas.

## Sistema visual y componentes

- Temas neutral, Brutalist, Soft Pop y Tangerine, con variables semánticas CSS y modos claro y oscuro. `src/app/globals.css` en Next y `src/styles/styles.css` en TanStack importan los mismos tres archivos de presets por nombre. `src/lib/preferences`, `src/stores/preferences` y `src/scripts/theme-boot.tsx` coordinan atributos HTML y almacenamiento de preferencias.
- Layouts sidebar, inset y floating. Colapso por icono u offcanvas. Ancho de contenido centrado o completo. Barra sticky o scroll. Las vistas Chat y Correo también tienen envoltorios de pantalla completa. Los formularios de autenticación comparten componentes y ofrecen dos composiciones.
- Shell con componentes para el sidebar adaptable, navegación principal, menú de usuario, buscador, selector de cuentas, ajustes de tema y layout y tarjeta de soporte. Next ubica estos componentes en `src/app/(main)/dashboard/_components/{header,sidebar}`; TanStack usa `src/routes/(main)/dashboard/-components/{header,sidebar}`. El menú de repositorios promociona Studio Admin y el selector se alimenta de usuarios de muestra. El selector de organización, el centro de notificaciones, la navegación filtrada por permisos y los breadcrumbs de aplicación deben conectar con datos del starter.
- El registro Next ofrece Geist, Inter, Noto Sans, Nunito Sans, Figtree, Roboto, Raleway, DM Sans, Public Sans, Outfit, Geist Mono, Geist Pixel Square, JetBrains Mono, Geist Serif, Noto Serif, Roboto Slab, Merriweather, Lora y Playfair Display. TanStack aporta un registro independiente de `next/font` y empaqueta Geist Serif con aviso propio. Revisar condiciones de cada fuente antes de redistribuir activos.
- Componentes empresariales de referencia colocados por pantalla: tablas y filtros de usuarios, tareas, roles y productos; métricas y gráficas de dashboards; detalle y acciones de archivos; formularios con campos de productos e imágenes; calendario, editor Kanban, interfaz de conversación y bandeja de correo. `src/lib/data-table-features.ts` concentra lógica reutilizable de tabla. `src/components/{app-logo,date-range-picker,simple-icon}.tsx` y `src/components/calendar/event-calendar-views.tsx` son componentes compartidos.

### Inventario de primitivas

Ambas variantes incluyen 63 archivos UI y comparten 62 nombres.

- `accordion`
- `alert`
- `alert-dialog`
- `aspect-ratio`
- `attachment`
- `avatar`
- `badge`
- `breadcrumb`
- `bubble`
- `button`
- `button-group`
- `calendar`
- `card`
- `carousel`
- `chart`
- `checkbox`
- `code-block`
- `collapsible`
- `combobox`
- `command`
- `context-menu`
- `dialog`
- `direction`
- `drawer`
- `dropdown-menu`
- `empty`
- `field`
- `hover-card`
- `input`
- `input-group`
- `input-otp`
- `item`
- `kbd`
- `label`
- `marker`
- `menubar`
- `message`
- `message-scroller`
- `native-select`
- `navigation-menu`
- `pagination`
- `popover`
- `progress`
- `questionnaire`
- `radio-group`
- `resizable`
- `scroll-area`
- `select`
- `separator`
- `sheet`
- `sidebar`
- `skeleton`
- `slider`
- `sonner` (solo Next)
- `spinner`
- `switch`
- `table`
- `tabs`
- `textarea`
- `toast` (solo TanStack)
- `toggle`
- `toggle-group`
- `tooltip`
- `trace`

## Infraestructura que se sustituye

| Responsabilidad | Next.js | TanStack Start | Integración objetivo |
|---|---|---|---|
| Rutas y enlaces | App Router, `next/link`, `next/navigation` | Rutas por archivos, `createFileRoute`, `Link`, `Outlet`, árbol generado | Rutas Laravel Rust, `Link` y navegación Inertia. |
| Carga de datos | Componentes del servidor, módulos locales y `cookies()` | `beforeLoad`, loaders y módulos locales | Props Inertia autorizadas por handlers; datos de muestra confinados al catálogo. |
| Escrituras de preferencias | `src/server/server-actions.ts` y `next/headers` | `createServerFn` y cookies TanStack | Acción de Laravel Rust con validación y persistencia; vista inicial coordinada con Inertia. |
| Documento raíz y metadatos | `layout.tsx`, tipo `Metadata`, sitemap | `__root.tsx`, `HeadContent`, `Scripts` | Documento raíz oficial e Inertia `Head`. |
| Imágenes y fuentes | `next/image`, `next/font/google`, `geist` | `img` nativo, carga de fuentes en cliente | Activos locales o autorizados; tamaño, accesibilidad y licencia explícitos. |
| Build | Next, adaptadores Cloudflare/Vercel, React Compiler | Vite con TanStack Start, Nitro, devtools y router plugin | Vite según el starter Laravel Rust; conservar solamente los plugins necesarios. |
| Datos de demos | Fixtures locales y mapa de logística con descarga externa de atlas | Fixtures locales y mapa de logística con descarga externa de atlas | Ejemplos etiquetados y reproducibles, sin llamadas externas implícitas en verificaciones visuales. |

Los patrones de UI y sus archivos pueden clasificarse como reutilizados o adaptados de upstream tras integrarlos. Los permisos, tenants, auditoría, autenticación y persistencia corresponden al framework o al starter. La cobertura funcional de esos módulos debe acreditarse en las pruebas de la aplicación generada.

## Dependencias declaradas por upstream

Se enumeran los manifiestos completos para evaluar cada incorporación. Las herramientas Next, TanStack Start/Router y Nitro son específicas de sus variantes. TanStack Table es una dependencia independiente del router.

| Paquete | Next.js | TanStack Start | Grupo |
|---|---|---|---|
| `@base-ui/react` | `^1.9.0` | `^1.9.0` | Runtime |
| `@dnd-kit/abstract` | `^0.5.3` | `^0.5.3` | Runtime |
| `@dnd-kit/helpers` | `^0.5.3` | `^0.5.3` | Runtime |
| `@dnd-kit/react` | `^0.5.3` | `^0.5.3` | Runtime |
| `@fullcalendar/react` | `^7.1.5` | `^7.1.5` | Runtime |
| `@hookform/resolvers` | `^5.9.2` | `^5.9.2` | Runtime |
| `@shadcn/react` | `^0.3.1` | `^0.3.1` | Runtime |
| `@tailwindcss/vite` | — | `^4.3.5` | Runtime |
| `@tanstack/react-devtools` | — | `^0.10.15` | Runtime |
| `@tanstack/react-router` | — | `latest` | Runtime |
| `@tanstack/react-router-devtools` | — | `^1.167.4` | Runtime |
| `@tanstack/react-router-ssr-query` | — | `^1.167.3` | Runtime |
| `@tanstack/react-start` | — | `^1.170.0` | Runtime |
| `@tanstack/react-table` | `^9.3.1` | `^9.3.1` | Runtime |
| `@tanstack/router-plugin` | — | `^1.132.0` | Runtime |
| `class-variance-authority` | `^0.7.1` | `^0.7.1` | Runtime |
| `cmdk` | `^1.1.1` | `^1.1.1` | Runtime |
| `cn` | `^0.5.2` | `^0.5.2` | Runtime |
| `d3-geo` | `^3.1.2` | `^3.1.2` | Runtime |
| `date-fns` | `^4.4.0` | `^4.4.0` | Runtime |
| `embla-carousel-react` | `^8.6.0` | `^8.6.0` | Runtime |
| `geist` | `^1.9.2` | — | Runtime |
| `input-otp` | `^1.5.0` | `^1.5.0` | Runtime |
| `lucide-react` | `^1.84.0` | `^1.84.0` | Runtime |
| `next` | `^16.4.6` | — | Runtime |
| `next-themes` | `^0.4.6` | — | Runtime |
| `nitro` | — | `^3.0.260903-beta` | Runtime |
| `radix-ui` | `^1.8.1` | — | Runtime |
| `react` | `^19.3.1` | `^19.3.1` | Runtime |
| `react-day-picker` | `^10.0.2` | `^10.0.2` | Runtime |
| `react-dom` | `^19.3.1` | `^19.3.1` | Runtime |
| `react-hook-form` | `^7.92.0` | `^7.92.0` | Runtime |
| `react-resizable-panels` | `^4.27.0` | `^4.27.0` | Runtime |
| `recharts` | `^3.8.0` | `^3.8.0` | Runtime |
| `shadcn` | `^4.23.1` | `^4.23.1` | Runtime |
| `shiki` | `^4.6.0` | `^4.6.0` | Runtime |
| `simple-icons` | `^16.39.0` | `^16.39.0` | Runtime |
| `sonner` | `^2.0.8` | — | Runtime |
| `tailwindcss` | — | `^4.1.18` | Runtime |
| `temporal-polyfill` | `^1.0.8` | `^1.0.8` | Runtime |
| `topojson-client` | `^3.1.0` | `^3.1.0` | Runtime |
| `tw-animate-css` | — | `^1.4.0` | Runtime |
| `vaul` | `^1.1.2` | — | Runtime |
| `zod` | `^4.6.7` | `^4.6.7` | Runtime |
| `zustand` | `^5.1.0` | `^5.1.0` | Runtime |
| `@biomejs/biome` | `^2.6.9` | `^2.6.9` | Desarrollo |
| `@tailwindcss/postcss` | `^4.3.5` | — | Desarrollo |
| `@tanstack/devtools-vite` | — | `^0.8.7` | Desarrollo |
| `@tanstack/router-cli` | — | `^1.168.1` | Desarrollo |
| `@types/d3-geo` | `^3.1.1` | `^3.1.1` | Desarrollo |
| `@types/node` | `^22.20.7` | `^22.20.7` | Desarrollo |
| `@types/react` | `^19.3.3` | `^19.3.3` | Desarrollo |
| `@types/react-dom` | `^19.3.0` | `^19.3.0` | Desarrollo |
| `@types/topojson-client` | `^3.1.5` | `^3.1.5` | Desarrollo |
| `@vitejs/plugin-react` | — | `^6.3.0` | Desarrollo |
| `babel-plugin-react-compiler` | `^1.0.0` | — | Desarrollo |
| `husky` | `^9.1.7` | `^9.1.7` | Desarrollo |
| `lint-staged` | `^17.6.3` | `^17.6.3` | Desarrollo |
| `postcss` | `^8.5.34` | — | Desarrollo |
| `tailwindcss` | `^4.1.5` | — | Desarrollo |
| `ts-node` | `^10.9.2` | `^10.9.2` | Desarrollo |
| `tw-animate-css` | `^1.4.0` | — | Desarrollo |
| `typescript` | `^6.0.3` | `^6.0.3` | Desarrollo |
| `vite` | — | `^8.4.0` | Desarrollo |

## Reproducción del inventario

```bash
git clone https://github.com/arhamkhnz/next-shadcn-admin-dashboard.git
git -C next-shadcn-admin-dashboard checkout --detach 57dba9d48237ea104a929942b98fbe9a199e6cdc
git -C next-shadcn-admin-dashboard ls-tree -r --name-only HEAD
git clone https://github.com/arhamkhnz/tanstack-shadcn-admin-dashboard.git
git -C tanstack-shadcn-admin-dashboard checkout --detach 868b59e5bab6beec29c7a5841261099250cd5604
git -C tanstack-shadcn-admin-dashboard ls-tree -r --name-only HEAD
```

La comparación de este documento se hizo sobre los archivos de las revisiones fijadas. La verificación visual del producto requiere capturas de la adaptación en escritorio, tablet y móvil, con dos modos de color y flujos de teclado, formularios, tablas, carga, vacío y error.

## Ejecución de upstream

Las dos instalaciones con `npm ci --ignore-scripts --no-audit --no-fund` terminaron con código 0 con Node 24.22.3 y npm 11.19.1. Los dos intentos de build terminaron con código 137. Next alcanzó la fase de compilación optimizada y TanStack transformó 4,890 módulos antes de comenzar a renderizar los bundles. Esos procesos no acreditan un build exitoso de los originales.
