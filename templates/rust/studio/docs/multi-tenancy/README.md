# Multi-tenancy

`tenancy::authorize` verifica membresía y organización activa. `Scope::query` aplica el predicado de alcance. `authorize_stored` vuelve a validar la membresía de jobs y credenciales externas. Usa claves foráneas compuestas de alcance para relaciones entre recursos. Archivos, notificaciones y exportaciones conservan ese mismo límite.

## PostgreSQL row-level security

PostgreSQL añade una frontera de base de datos sobre los predicados de aplicación:

- La migración `0008_01_01_000000_add_postgres_row_level_security` busca las tablas con columna `scope_id` y les aplica `FORCE ROW LEVEL SECURITY` con una política `tenant_isolation` (`using` y `with check`). `audit_events` limita lecturas y deja abiertas las inserciones; `starter_api_tokens` queda fuera porque la autenticación resuelve el token antes de conocer el tenant.
- `tenant_scope` envuelve cada petición web autenticada en una transacción y fija `app.scope_id` con `set_config(..., true)`. Las llamadas bearer y el webhook entrante abren su propia transacción con `tenancy::set_database_scope`. El ajuste es local a la transacción y no vuelve al pool.
- Los recursos generados llaman a `tenancy::protect_postgres(tx, tabla)` en su migración. La migración `0008` también cubre recursos generados con anterioridad.
- `TestPostgresRowLevelSecurityIsolatesScopedTables` comprueba lecturas y escrituras cruzadas con un rol no propietario. El aislamiento de aplicación sigue siendo obligatorio: RLS es la segunda defensa, no un sustituto de `Scope::query`.

Los perfiles Admin (sin tenancy) y SQLite/MySQL no abren la transacción de alcance; su aislamiento sigue en el código de aplicación.
