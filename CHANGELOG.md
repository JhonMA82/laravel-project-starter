# Cambios

## Sin publicar

- `lps capabilities add` para habilitar capacidades homologadas en una aplicación Studio Admin existente, con plan revisable, preflight contra ediciones concurrentes, soporte Go/Rust y migración forward-only de tenancy para Rust.
- `lps profiles list` y el modo global `--non-interactive`.
- `lps setup` ofrece iniciar y abrir la aplicación tras una configuración correcta; `--no-start` suprime la pregunta y `lps dev` sigue esperando `/up` antes de abrir el navegador.
- Subsistema `upstream` con manifiesto, lock, comparación de tres vías, comandos no interactivos,
  pruebas con fixtures y workflows de monitorización/verificación.
- CI: normalización LF con `.gitattributes` y formato del overlay Studio corregido.
- Componentes empresariales separados por responsabilidad, con barrel de compatibilidad.
- Localización EN/ES de shell, autenticación, preferencias, dashboard, usuarios, roles y
  organizaciones; formato regional de fechas y números.
- Catorce Agent Skills propias ampliadas y skill `upstream-maintenance` para el generador.
- Prueba E2E de aislamiento de Customer por id directo.
- Localización EN/ES de las superficies estáticas restantes y de las páginas de recurso generadas.
- Demo OMP Supplier fuera del repositorio con workspace, contactos, documentos y acción de estado.

## 0.1.0

- Laravel Rust 0.1.4, Inertia 3 y Studio Admin MIT.
- Perfiles Admin, SaaS y Enterprise y CLI autónoma.
- Cuenta, RBAC, auditoría, organizaciones, documentos, notificaciones, aprobaciones y exportaciones.
- Customers opcional, galería Studio y guías para agentes.

Consulta el alcance y las integraciones pendientes en [verificación](docs/verification/README.md).
