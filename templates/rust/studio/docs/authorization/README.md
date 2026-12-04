# Autorización

Los grants usan el esquema de Spatie Permission Rust (`roles`, `permissions`, pivotes y `team_id`); el alcance global usa team 0 y cada organización su id. Los roles globales se administran en `/admin/roles`. Los de organización viven en `/settings/roles` con alcance activo. Los usuarios de plataforma se gestionan en `/admin/users`.

Los recursos generados exponen permisos `<clave>.read`, `.create`, `.update`, `.delete` y `.export`. Cada handler usa `access::require`. La sesión identifica al usuario y la policy decide con sus grants. Prueba una operación permitida y otra denegada por cada cambio relevante.
