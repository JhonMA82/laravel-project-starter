# Aplicación Rust Admin Starter

Este proyecto incluye su backend Laravel Rust, frontend Inertia y React, migraciones y herramientas de generación. Los roles y permisos usan Spatie Permission Rust (`roles`, `permissions`, pivotes y `team_id`); el alcance global usa team 0 y cada organización su id. Revisa `starter.json` para ver el perfil y las opciones disponibles.

```sh
npm ci
cargo run --locked -- migrate
```

Ejecuta `lps setup` (o al menos `npm ci`) antes de `lps dev`/`npm run dev`; sin `node_modules` el wrapper muestra la instrucción y no arranca Vite. Si elegiste PostgreSQL, inicia el servidor y ajusta `DATABASE_URL` a una base existente. Define `STARTER_ADMIN_NAME`, `STARTER_ADMIN_EMAIL` y `STARTER_ADMIN_PASSWORD` en la terminal y ejecuta `cargo run --locked -- starter:admin`. Inicia web, worker y Vite con `npm run dev`.

```sh
python tools/starter.py doctor
python tools/starter.py make:module procurement
python tools/starter.py make:resource Supplier --module procurement --fields 'name:string,email:email,status:enum(active|inactive)' --audit --tests
cargo run --locked -- migrate
```

Agrega `--tenant` al recurso si pertenece a una organización. Consulta las guías de [arquitectura](docs/architecture/README.md), [generación](docs/resource-generator/README.md) y [despliegue](docs/deployment/README.md). Las skills oficiales y del starter están en `.agents/skills`.
