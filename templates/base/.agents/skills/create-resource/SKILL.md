---
name: create-resource
description: Generate a persisted administrative CRUD resource from fields or a JSON specification.
---

# create resource

Run python tools/starter.py make:resource <Name> --dry-run --fields 'name:string'. Add --module, --audit, --tenant and --tests where relevant. Keep typed descriptors in src/starter/generated. Run migrate, cargo test and a browser CRUD path. Check scopes and compound relation keys.
