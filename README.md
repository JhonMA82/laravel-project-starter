# Rust Admin Starter

*From domain to production.*

Starter administrativo con Laravel Rust 0.1.4, Inertia 3, React 19, TypeScript estricto, Vite Plus y Studio Admin. Las aplicaciones generadas incluyen su propia CLI para crear recursos, módulos y dashboards.

| Perfil | Capacidades | Base por defecto |
| --- | --- | --- |
| Admin | Cuenta, usuarios, RBAC global, auditoría, documentos, notificaciones, preferencias y API externa | SQLite |
| SaaS | Admin, organizaciones, roles por organización, invitaciones, suscripciones locales, entitlements y cuotas | PostgreSQL |
| Enterprise | Admin, aprobaciones, exportación asíncrona y webhooks firmados. Organizaciones configurables | PostgreSQL |

Customers y la galería Studio son opciones independientes. La galería identifica sus datos demostrativos. El dashboard consulta la base de datos de la aplicación.

## Inicio rápido

Instala Python 3.11+, Git, Node 24 LTS compatible y Rust 1.99.0 con rustfmt y clippy.

```sh
python starter.py new "Mi Administración" --identifier mi-admin --profile admin --database sqlite --customers
cd mi-admin
npm ci
cargo run --locked -- migrate
```

Define `STARTER_ADMIN_NAME`, `STARTER_ADMIN_EMAIL` y `STARTER_ADMIN_PASSWORD` en el entorno de la terminal. Usa una contraseña única de 16 a 72 bytes.

```sh
cargo run --locked -- starter:admin
npm run dev
```

Para PostgreSQL crea la base y ajusta `DATABASE_URL` antes de migrar. El generador crea un `.env` local con una clave aleatoria. Con la CLI oficial instalada puedes usar `laravel migrate` y `laravel dev`.

## Añade un módulo

```sh
python tools/starter.py make:module procurement
python tools/starter.py make:resource Supplier --module procurement --fields 'name:string,email:email,status:enum(active|inactive)' --permissions --audit --tests
python tools/starter.py make:dashboard procurement --resources procurement.suppliers
cargo run --locked -- migrate
```

Añade `--tenant` cuando el recurso pertenezca a organizaciones. Usa `--dry-run` para inspeccionar los destinos.

## Guías

- [Instalación y perfiles](docs/getting-started/README.md)
- [Arquitectura](docs/architecture/README.md)
- [Generador](docs/resource-generator/README.md)
- [Componentes y galería](docs/components/README.md)
- [Verificación](docs/verification/README.md)
- [Despliegue](docs/deployment/README.md)
- [Procedencia y licencias](docs/research/upstream-provenance.md)
- [Mantenimiento upstream](docs/upstream/README.md)
- [Localización](docs/development/i18n.md)
- [Seguridad](docs/security/README.md)
