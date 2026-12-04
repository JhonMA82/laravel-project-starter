# Workflows

En Enterprise, abre `/enterprise`, crea una solicitud de aprobación y ejecuta el worker hasta que el workflow espere una decisión. Al aprobar o rechazar, el workflow reanuda sus pasos persistidos. Una exportación escribe un CSV privado que el actor puede descargar.

```sh
cargo run --locked -- queue:work
cargo run --locked -- schedule:work
```

Activa `WORKFLOW_STORE=database` en entornos persistentes. Revisa `src/starter/enterprise.rs` y las pruebas `operations.spec.ts`.
