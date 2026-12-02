# Demostración OMP — Supplier

Fecha: 2026-12-02. Aplicación **fuera** del repositorio: `/tmp/omp-supplier-demo`.
Perfil `saas`, SQLite, tenancy activa, locale `en`, sin Customers.

## Instrucción

“Implementa un módulo real de proveedores con contactos, documentos, estados, listados, filtros,
paginación, formularios, permisos, auditoría, relaciones, dashboard, una acción de dominio
personalizada y pruebas, usando la infraestructura del starter sin convertir el ejemplo en una
dependencia del motor.”

## Comandos ejecutados

```sh
python starter.py new "OMP Supplier Demo" --identifier omp-supplier-demo \
  --profile saas --database sqlite --locale en --no-customers --target /tmp/omp-supplier-demo
cd /tmp/omp-supplier-demo
python tools/starter.py make:module procurement --label Procurement
python tools/starter.py make:resource Supplier --module procurement \
  --fields 'name:string,email:email,status:enum(active|inactive|suspended),notes:text?' \
  --audit --tenant --tests
python tools/starter.py make:resource SupplierContact --module procurement \
  --fields 'supplier_id:relation(procurement_suppliers),name:string,email:email,role:string?' \
  --audit --tenant --tests
python tools/starter.py make:dashboard procurement \
  --resources procurement.suppliers,procurement.supplier-contacts
```

## Extensiones de dominio

| Archivo | Función |
| --- | --- |
| `src/starter/generated/procurement/workspace.rs` | Workspace, contactos, documentos y acción de estado |
| `src/starter/generated/mod.rs` | Registro de las rutas del workspace |
| `resources/js/pages/Starter/Generated/SupplierWorkspace.tsx` | UI del workspace |
| `resources/js/pages/Starter/ResourceShow.tsx` | Enlace “Workspace” solo para `procurement.suppliers` |
| `src/starter/generated/procurement/supplier.rs` | Búsqueda, filtro por estado y orden |
| `tests/procurement_workspace.rs` | Migración y autenticación de rutas |
| `tests/e2e/supplier_workspace.spec.ts` | Flujo real de supplier/contacto/documento/estado |

Rutas: `GET /procurement/suppliers/{id}/workspace`, `POST …/status`, `POST …/contacts`,
`POST …/documents`, `GET …/documents/{document}/download`. Cada mutación exige permiso, resuelve el
scope de organización y escribe auditoría en la misma transacción. Los documentos usan
`documents::attach`/`list_for_target`/`download_for_target` con `target_type = "suppliers"`.

## Evidencia

```text
cargo test --locked
running 1 test  procurement_workspace ... ok
running 2 tests generated_procurement_suppliers ... ok
running 1 test  welcome ... ok

npm run check
All 103 files formatted; no lint/type errors in 88 files

npx playwright test tests/e2e/supplier_workspace.spec.ts --project=desktop
1 passed (22.9s)
```

El E2E crea una organización, un Supplier, entra al workspace, añade un contacto, sube un PDF,
espera al worker y suspende el proveedor. No se modificó el motor CRUD genérico de la plantilla; el
único cambio de UI compartida está en la app de demostración y está condicionado a la clave
`procurement.suppliers`.

## Copias de referencia

- `docs/verification/omp-supplier-demo/workspace.rs`
- `docs/verification/omp-supplier-demo/SupplierWorkspace.tsx`
- `docs/verification/omp-supplier-demo/supplier_workspace.spec.ts`

## Límites

La app de demostración no se versiona en el repositorio; es un artefacto de verificación. No se
ejecutó una actualización oficial de Laravel Rust sobre ella. Los contactos usan el recurso
generado con relación y el workspace; no se añadió un motor alternativo.
