---
name: create-dashboard
description: Add a dashboard page with real, organization-scoped metrics. Use for KPI, recent activity or resource counts; not for a BI engine or fictional demo data.
---

# Create a dashboard

## Command

```sh
python tools/starter.py make:dashboard procurement \
  --resources procurement.suppliers,procurement.contracts \
  --title Procurement
```

`--dry-run` prints destinations. The generator creates:

- `src/starter/generated/dashboards/<module>.rs` — scoped counts and recent activity.
- `resources/js/pages/Starter/Generated/Dashboard<Module>.tsx` — cards and timeline.
- catalog and route registration.

## Metrics contract

- Count through `scope.query(...)`, never a global table query.
- Return `{label, value, href}`; the label is translatable UI text.
- Recent activity selects only fields the user may see.
- Large aggregates run in SQL; do not load rows to count them in Rust or React.
- Empty metrics render `EmptyState`; never invent sample numbers in a functional dashboard.

## Custom widget

Extend the generated Rust handler with an aggregate query, then add a typed component in
`resources/js/components/dashboards/`. Keep the prop shape explicit; no `any`.

## Acceptance

- The dashboard route renders for an authorized user.
- A second organization sees its own counts.
- An unauthorized user does not receive the metric.
- No fictional data appears outside the optional Studio gallery.

## References

`docs/resource-generator/README.md` · `src/starter/mod.rs` dashboard composition · `resources/js/components/dashboards/`
