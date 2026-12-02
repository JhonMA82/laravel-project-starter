# Seguridad

## Controles

- Autenticación y sesión de Laravel Rust; hash de contraseña del framework.
- RBAC persistido y policies; el servidor decide, el frontend solo oculta.
- Scope de organización resuelto en el servidor para consultas, archivos, jobs y exportaciones.
- Webhooks firmados sobre el cuerpo original; credenciales API con hash, alcance y revocación.
- Auditoría con redacción de campos sensibles.
- Secretos fuera del repositorio; `.env.example` solo documenta nombres.

## Pruebas negativas obligatorias

- Lectura/escritura/borrado de un id de otra organización.
- Relación cruzada entre tenants.
- Manipulación del `organization_id` en formulario o URL.
- Escalación de privilegios al editar roles.
- Acceso tras revocar membresía o desactivar cuenta.
- Descarga de archivo de otra organización.
- Exportación cruzada y job reanudado sin contexto autorizado.
- Carrera de cuota con dos creaciones concurrentes.

Las pruebas existentes cubren permisos, desactivación de sesión, archivos privados, credenciales
revocadas y una lectura cruzada de Customer por id. La matriz completa por recurso sigue pendiente.

## Operación

```sh
cargo audit --file templates/base/Cargo.lock
npm audit --prefix templates/base
npm audit --prefix profiles/examples
python -m unittest discover -s tests/upstream -v
```

No se relajan restricciones para obtener CI verde. Un cambio de licencia upstream bloquea la
sincronización; un cambio de dependencia requiere lockfile y revisión.
