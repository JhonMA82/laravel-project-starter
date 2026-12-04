# Arquitectura

`src/app.rs` registra Laravel Rust, sesiones, migraciones e Inertia. `src/starter/mod.rs` compone los módulos. Las pantallas viven en `resources/js/pages/Starter`. Vite prepara el manifiesto de assets.

| Capa | Contrato |
| --- | --- |
| Identidad | Usuario y guard oficiales. Alta inicial con `starter:admin` |
| Autorización | Grants persistidos y policy nativa en `access.rs` |
| Dominio | Scope autorizado antes de usar tablas con `scope_id` |
| Presentación | Inertia comparte navegación, apariencia, permisos y organización |
| Mutaciones | Validación, persistencia y auditoría en transacción |
| Procesos | Jobs, scheduler y workflow nativos. El job vuelve a comprobar el alcance |
| API | `/api/v1`, credenciales independientes con autorización efectiva |
| Generación | El mismo esquema produce descriptores Rust y tipos TypeScript |

Agrega migraciones hacia adelante al cambiar datos desplegados. El código generado ejecuta el framework y sus dependencias desde sus lockfiles.
