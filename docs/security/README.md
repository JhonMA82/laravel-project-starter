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
cargo audit --file templates/rust/studio/Cargo.lock
npm audit --prefix templates/rust/studio
npm audit --prefix profiles/examples
go test ./internal/upstream/... -count=1
```

No se relajan restricciones para obtener CI verde. Un cambio de licencia upstream bloquea la
sincronización; un cambio de dependencia requiere lockfile y revisión.

## Social login (OAuth)

Social login is opt-in. Register the provider callback as
`${APP_URL}/auth/{provider}/callback` and set the provider credentials the
framework expects (`GITHUB_CLIENT_ID`/`GITHUB_CLIENT_SECRET`,
`GOOGLE_CLIENT_ID`/`GOOGLE_CLIENT_SECRET`, or
`MICROSOFT_CLIENT_ID`/`MICROSOFT_CLIENT_SECRET`). Set
`STARTER_SOCIAL_LOGIN=true` to show the provider buttons on the sign-in and
registration pages; the backend routes exist regardless, but an unconfigured
provider returns `404`.

The callback only links an existing account when the provider reports the email
as verified. New accounts receive a random password hash, so social users cannot
sign in with a password until they set one through the password-reset flow. When
the provider links an account whose email was never verified, the callback also
rotates that account's password to a random hash and clears its remember token.
That closes the pre-hijack path where an attacker registers the victim's email
first with a chosen password; the old credential and remember cookie stop
working. Provider tokens are not persisted. An unverified provider email is
rejected.

## Two-factor sign-in by email

Set `STARTER_EMAIL_OTP=true` to require a second factor for password logins.
After a correct password, the application generates a six-digit code, stores
only its bcrypt hash in `two_factor_codes`, and emails the code. The code expires
after ten minutes, is consumed once, and verification is rate limited to six
attempts per minute per user. The pending user lives in the encrypted session;
the password is never re-sent.

Email delivery must work before enabling this: if the mail transport fails, the
login fails closed instead of signing the user in. The reset-password and social
login flows are separate entry points; social logins are also challenged by the
email code when the policy is enabled. `STARTER_EMAIL_OTP` defaults
to `false` so local development without a mail transport keeps working.

## Distribución

`lps update` instala solo releases firmadas: verifica `checksums.txt.sig` con la
clave Ed25519 embebida y después el SHA-256 del archivo. Sin firma, sin ancla de
confianza o con una clave desconocida se rechaza la actualización. La rotación y
revocación están documentadas en [release-signing.md](release-signing.md).
