# Diagnóstico

| Síntoma | Comprobación |
| --- | --- |
| El instalador pregunta por PHP | Comprueba `laravel --version`. La aplicación también funciona directamente con Cargo |
| Falta el manifiesto frontend | Ejecuta `npm ci` y `npm run build` |
| Base inaccesible | Revisa `DB_CONNECTION` y `DATABASE_URL`. Ejecuta `doctor --deep` |
| Job pendiente | Inicia el worker. Comprueba que comparte base, almacenamiento y clave con el servidor |
| Organización denegada | Comprueba membresía activa, estado de cuenta y estado de organización |
| Módulo ausente | Revisa las features de Cargo y `starter.json` |
