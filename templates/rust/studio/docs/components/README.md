# Sistema visual y catálogo

Abre `/components` con sesión iniciada. `--examples` agrega `/studio`. Los archivos adaptados y sus licencias constan en el [inventario](../research/studio-admin-inventory.md).

| Componente | Contrato de uso |
| --- | --- |
| AppShell | `children`, `title` y breadcrumbs. Reutiliza navegación dinámica, usuario, buscador y organización |
| PageContainer, PageHeader, SectionHeader | Estructura y acciones de página |
| DataTable y controles | Columnas, filas, selección y orden controlados. Paginación y filtros se delegan a parámetros validados por el servidor |
| ResourceForm, FormField, FormErrors | Etiquetas enlazadas y validación de servidor en los formularios Inertia |
| FileUploader, Combobox, MultiSelect, DateRangePicker | Entradas controladas con selección accesible y estados de carga |
| StatsCard, ChartCard, DashboardGrid, ActivityTimeline | Métricas obtenidas por el handler |
| ConfirmDialog, UnsavedChangesGuard | Confirmación y guard de salida |
| EmptyState, LoadingState, ErrorState, SkeletonPage | Estados accesibles |
| ResourceDetail, ResourceActions, StatusBadge, PermissionGate | Presentación de un recurso y de las acciones autorizadas por el handler |

Los contratos TypeScript están en `resources/js/components/enterprise.tsx` y `components/resources`.
