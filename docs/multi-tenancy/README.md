# Multi-tenancy

## Go Studio (PostgreSQL)

`starter.TenantMiddleware` resuelve la organización activa desde la sesión y
revalida la membresía; las peticiones con token bearer la resuelven desde el
token. Cada consulta con alcance lleva además su predicado explícito de
`organization_id`.

PostgreSQL añade una frontera de base de datos:

- `starter_documents` y `starter_notifications` usan una política
  `tenant_isolation` para lectura y escritura.
- `audit_events` limita las lecturas a la organización activa pero mantiene
  abiertas las inserciones, porque crear o cambiar de organización y las
  acciones de plataforma auditan otra organización. La tabla sigue siendo
  append-only.
- La organización activa viaja en el ajuste `app.organization_id`.
  `tenant.WithDBTenant` abre una transacción, lo fija con `SET LOCAL` y ejecuta
  dentro la petición, la llamada API o el job de exportación. Las conexiones del
  pool nunca conservan el ajuste.
- Las tablas usan `FORCE ROW LEVEL SECURITY`, así que el propietario también
  queda sujeto a las políticas.

Conecta la aplicación con un rol que no sea superusuario: PostgreSQL siempre
salta RLS para superusuarios. SQLite y MySQL no tienen RLS: se apoyan solo en
los predicados de aplicación. Las tablas enterprise (`starter_approvals`,
`starter_exports`, endpoints y entregas de webhooks, tokens de API y bandeja de
webhooks) siguen apoyándose en los predicados de aplicación y las claves
compuestas en v1.

## Rust

`tenancy::authorize` verifica membresía y organización activa. `Scope::query` aplica el predicado de alcance. `authorize_stored` vuelve a validar la membresía de jobs y credenciales externas. Usa claves foráneas compuestas de alcance para relaciones entre recursos. Archivos, notificaciones y exportaciones conservan ese mismo límite.

Rust mantiene el aislamiento en el código de aplicación y sus claves compuestas; RLS en PostgreSQL no está implementado en este backend.
