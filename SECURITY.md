# Seguridad

Reporta incidencias en privado al mantenedor que distribuyó esta copia. Incluye versión, perfil, condiciones de la comprobación defensiva e impacto con datos descartables.

Usa HTTPS, cookies seguras, configuración de proxy y un rol de base de datos de mínimos privilegios. Cada entorno utiliza su propia clave. Los tokens de API se muestran una vez y se conservan como hashes. Las claves de webhooks se cifran con la clave de la aplicación. Los documentos se sirven por rutas autorizadas.

Cada recurso nuevo comprueba los permisos en Laravel Rust y prueba rechazo a cuentas sin grant. En perfiles con organizaciones también comprueba el alcance autorizado y el rechazo a accesos entre organizaciones.
