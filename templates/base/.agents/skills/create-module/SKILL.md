---
name: create-module
description: Add a domain module and integrate its routes, permission vocabulary and navigation.
---

# create module

Run python tools/starter.py make:module <slug>. Generate the initial resource under that module, then add behavior in its owned module. Use src/starter/customers.rs for relations, files and audit. Complete the module with an authorized route test, a rejected request, a migration and a navigation entry.
