# Generar recursos administrativos

El generador local necesita Python 3.11 o posterior y el componente `rustfmt` de Rust. Ejecútalo desde la aplicación. Los comandos corren en Windows, macOS y Linux.

## Generar un recurso

```bash
python tools/starter.py make:resource Supplier --module procurement --fields "name:string,email:email?,status:enum(active|inactive)" --audit --dry-run
python tools/starter.py make:resource Supplier --module procurement --fields "name:string,email:email?,status:enum(active|inactive)" --audit
cargo run -- migrate
cargo test --test generated_procurement_suppliers
```

`--dry-run` enumera los archivos previstos y comprueba colisiones. Cada recurso añade un modelo nativo, una migración, un contrato TypeScript y pruebas de esquema y autorización. El descriptor Rust enlaza rutas, permisos, validación, navegación y páginas Inertia compartidas. El recurso anterior estará en `/procurement/suppliers`. Sus permisos son `procurement.suppliers.read`, `procurement.suppliers.create`, `procurement.suppliers.update`, `procurement.suppliers.delete` y `procurement.suppliers.export`.

El alcance por defecto sigue el perfil generado. `--tenant` exige la capacidad de organizaciones y `--no-tenant` declara un recurso global. Una relación referencia una tabla generada anteriormente y conserva el alcance del recurso que la declara.

## Especificación declarativa

Guarda la definición siguiente como `supplier.json` y ejecútala con `python tools/starter.py make:resource --spec supplier.json` en una aplicación donde el recurso todavía no exista.

```json
{
  "resource": "Supplier",
  "module": "procurement",
  "tenant_scoped": true,
  "auditable": true,
  "fields": {
    "name": {"type": "string", "searchable": true, "sortable": true},
    "email": {"type": "string", "format": "email", "required": false, "unique": true},
    "status": {"type": "enum", "values": ["active", "inactive"], "filterable": true}
  }
}
```

Los tipos son `string`, `email`, `text`, `integer`, `decimal`, `boolean`, `date`, `datetime`, `uuid`, `enum`, `json` y `relation`. La opción `table` de una relación contiene el nombre SQL del recurso de destino. Los campos aceptan `required`, `searchable`, `filterable`, `sortable`, `unique` y `label`. El generador valida los tipos de filtro, nombres reservados, opciones, alcance de relaciones y colisiones antes de crear archivos. La autoridad de validación durante el uso permanece en el servidor.

## Módulos y dashboards

```bash
python tools/starter.py make:module inventory
python tools/starter.py make:dashboard procurement-metrics --resources procurement.suppliers --title "Compras"
python tools/starter.py list:components
```

`make:module --spec module.json` acepta un objeto con `module`, `label` y una matriz `resources`. Declara primero los recursos referenciados por otros recursos. El dashboard anterior se abre en `/dashboards/procurement-metrics` y usa conteos reales de los recursos que el usuario puede consultar en su ámbito activo.

Los módulos, recursos y dashboards se registran en `tools/starter-catalog.json`. Edita los archivos individuales del módulo para extender el dominio. El generador mantiene el índice `src/starter/generated/mod.rs` y detecta ediciones incompatibles a ese índice.

## Diagnóstico

```bash
python tools/starter.py doctor
python tools/starter.py doctor --deep
python tools/starter.py verify
```

`doctor --deep` consulta el estado de las migraciones con Laravel Rust. En `verify`, usa `--browsers` para incluir Playwright y `--audit` para auditar dependencias, con `cargo-audit` instalado.
