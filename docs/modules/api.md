# API externa

`GET /api/v1/documents?page=1` devuelve documentos genéricos del alcance autorizado y un bloque `pagination`. Obtén un token con propósito `documents.read` desde `/settings/api-tokens`. Envía `Authorization: Bearer <credencial>`. La respuesta de alta muestra su valor una vez. La revocación y la pérdida de pertenencia invalidan su acceso.

Enterprise permite credenciales para recibir eventos en `/api/v1/webhooks/{id}`. El contrato espera `event_id`, `topic`, tiempo Unix en `X-Starter-Timestamp` y firma HMAC-SHA256 del tiempo, un punto y el cuerpo exacto. La ventana temporal es de cinco minutos. La bandeja registra el identificador y el hash para deduplicación. El framework aplica limitación de solicitudes a ambos endpoints.

Al agregar APIs de dominio, registra las rutas en el grupo API oficial, deriva el alcance de una credencial persistida y consulta antes de responder. Reutiliza la paginación y los errores de `src/starter/external_api.rs`.
