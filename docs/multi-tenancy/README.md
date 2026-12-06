# Multi-tenancy

## Go Studio (PostgreSQL)

`starter.TenantMiddleware` resuelve la organización activa desde la sesión y
revalida la membresía; las peticiones con token bearer la resuelven desde el
token. Cada consulta con alcance lleva además su predicado explícito de
`organization_id`.

PostgreSQL añade una frontera de base de datos:

- `starter_documents`, `starter_notifications`, `starter_approvals`,
  `starter_exports`, `starter_webhook_inbox`, `starter_webhook_endpoints` y
  `starter_webhook_deliveries` usan una política `tenant_isolation` para lectura
  y escritura.
- `audit_events` limita las lecturas a la organización activa pero mantiene
  abiertas las inserciones, porque crear o cambiar de organización y las
  acciones de plataforma auditan otra organización. La tabla sigue siendo
  append-only.
- `starter_api_tokens` queda fuera de RLS: las peticiones bearer y de webhooks
  deben resolver el token antes de conocer la organización. El hash
  inadivinable acota esa búsqueda y solo aporta el tenant de las consultas
  posteriores.
- La organización activa viaja en el ajuste `app.organization_id`.
  `tenant.WithDBTenant` abre una transacción, lo fija con `SET LOCAL` y ejecuta
  dentro la petición web, la llamada API, el job de exportación y el job de
  entrega de webhooks. Las conexiones del pool nunca conservan el ajuste.
- Las tablas usan `FORCE ROW LEVEL SECURITY`, así que el propietario también
  queda sujeto a las políticas.

Conecta la aplicación con un rol que no sea superusuario: PostgreSQL siempre
salta RLS para superusuarios. SQLite y MySQL no tienen RLS: se apoyan solo en
los predicados de aplicación.

## Rust

`tenancy::authorize` verifica membresía y organización activa. `Scope::query` aplica el predicado de alcance. `authorize_stored` vuelve a validar la membresía de jobs y credenciales externas. Usa claves foráneas compuestas de alcance para relaciones entre recursos. Archivos, notificaciones y exportaciones conservan ese mismo límite.

Rust mantiene el aislamiento en el código de aplicación y sus claves compuestas, y añade RLS en PostgreSQL: la migración `0008` protege toda tabla con `scope_id`, el middleware `tenant_scope` abre una transacción por petición y fija `app.scope_id`, y las rutas bearer y el webhook entrante fijan el mismo ajuste en su transacción. `starter_api_tokens` queda fuera porque la autenticación resuelve el token antes del tenant. `tests/rls.rs` prueba lecturas y escrituras cruzadas con un rol no propietario.
