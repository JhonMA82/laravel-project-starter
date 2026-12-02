# Multi-tenancy

`tenancy::authorize` verifica membresía y organización activa. `Scope::query` aplica el predicado de alcance. `authorize_stored` vuelve a validar la membresía de jobs y credenciales externas. Usa claves foráneas compuestas de alcance para relaciones entre recursos. Archivos, notificaciones y exportaciones conservan ese mismo límite.

Se evaluó RLS como defensa adicional para PostgreSQL. El aislamiento usado en ambos motores reside en el código de aplicación y sus claves compuestas.
