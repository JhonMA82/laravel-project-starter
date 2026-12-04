# Autenticación

Cuenta, registro configurable, recuperación, verificación, cambio de contraseña y revocación de otras sesiones usan primitivas del framework. `STARTER_REGISTRATION` comienza desactivado. El administrador se crea mediante `starter:admin`. Configura transporte de correo real para usuarios finales.

El login social OAuth para Google, GitHub y Microsoft está implementado con vinculación por correo verificado y se activa con `STARTER_SOCIAL_LOGIN=true`. El segundo factor por código de correo se activa con `STARTER_EMAIL_OTP=true`; genera códigos de un solo uso, con caducidad y límite de intentos. Consulta [seguridad](../../../docs/security/README.md) y la [matriz](../verification/README.md).
