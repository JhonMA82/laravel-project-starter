# Codex y Oh My Pi

Abre la raíz de la aplicación. Codex puede leer las skills en `.agents/skills`. Si Oh My Pi usa su descubrimiento nativo, copia las carpetas de `.agents/skills` a `.omp/skills`. Conserva un directorio por skill y AGENTS.md en la raíz.

Pide al agente crear un módulo Procurement con un recurso Supplier, permisos, auditoría y dashboard. La prueba de autonomía movió la aplicación y ejecutó estos comandos dentro de ella.

```sh
python tools/starter.py make:module procurement
python tools/starter.py make:resource Supplier --module procurement --fields 'name:string,email:email,status:enum(active|inactive)' --permissions --tenant --audit --tests
python tools/starter.py make:dashboard procurement --resources procurement.suppliers
cargo run --locked -- migrate
```

La prueba demostró creación y lectura de Supplier y rechazo a usuarios sin permisos. Los contactos y adjuntos se implementaron en Customers. Usa ese módulo para extender el detalle de Supplier cuando tu dominio lo requiera.

[Documentación de Oh My Pi](https://github.com/can1357/oh-my-pi/blob/main/docs/skills.md)

## Mantenimiento del starter

La skill `upstream-maintenance` vive en `.agents/skills/` del repositorio generador (no se copia a
las aplicaciones). Antes de aceptar una actualización de Laravel Rust o Studio Admin, lee
`docs/upstream/README.md` y ejecuta `python starter.py upstream plan`. El lock y el código se
commitean juntos.

Las aplicaciones generadas reciben las 14 skills propias en `.agents/skills/`, incluido el mapa de
componentes (`application`, `data-tables`, `forms`, `feedback`, `dashboards`) y la localización en
`resources/js/studio/i18n.tsx`.
