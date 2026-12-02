# Instalación y perfiles

Sigue el [inicio rápido](../../README.md). `rust-toolchain.toml` fija el toolchain. La CLI de Laravel 0.3.0 es opcional después del scaffolding.

```sh
python starter.py new "Panel interno" --profile admin --no-customers --no-examples
python starter.py new "Operación SaaS" --profile saas --database postgres --customers
python starter.py new "Backoffice" --profile enterprise --no-tenancy --database sqlite --examples
```

Revisa `python starter.py new --help` para elegir tema, idioma regional, almacenamiento y Docker. En la aplicación generada ejecuta `python tools/starter.py doctor` y luego `python tools/starter.py doctor --deep`. En Windows usa `py -3` si el alias `python` abre Microsoft Store y `$env:NOMBRE` al definir variables en PowerShell.
