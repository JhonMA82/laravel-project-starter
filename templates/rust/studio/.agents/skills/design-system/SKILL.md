---
name: design-system
description: Apply the Studio Admin visual system, tokens, presets, themes and responsive shell. Use for UI work in the starter or a generated app; pair with the design skill for new screens.
---

# Design system

## Sources of truth

- `resources/css/app.css` — Tailwind 4 entry and shared tokens.
- `resources/css/presets/*.css` — `default`, `brutalist`, `soft-pop`, `tangerine` presets.
- `resources/css/shadcn-utilities.css` — compatibility utilities.
- `resources/js/components/ui/` — shadcn primitives (adapted, MIT).
- `resources/js/layouts/app-shell.tsx` — shell, sidebar, header, command palette.
- `resources/js/studio/theme.ts` — preset metadata.
- `profiles/examples/` — optional gallery; never the functional dashboard.

## Rules

- Use semantic tokens (`bg-background`, `text-muted-foreground`, `border`) instead of raw colours.
- Light and dark must both pass; test with the theme toggle.
- Responsive: sidebar collapses, tables scroll, forms stay single-column on mobile.
- Keyboard: visible focus, labelled controls, `aria-current` on navigation, escape closes overlays.
- Keep the Studio gallery isolated behind `studio-examples`; do not import gallery data into a
  functional page.
- Do not introduce Next.js or TanStack Start APIs. Adapt components to Inertia.

## Adding a primitive

1. Copy from `src/components/ui` upstream or `shadcn` registry.
2. Replace Next-specific imports with local equivalents.
3. Keep the MIT notice/provenance in `docs/research/upstream-provenance.md` when copied.
4. Add the component to `resources/js/pages/Starter/Components.tsx` with variants and states.
5. Verify keyboard and both themes in the browser.

## Acceptance

- `npm run check`, `npm run types:check`, `npm run build` pass.
- Playwright visual/shell checks pass at desktop, tablet and mobile widths.
- No raw hex colour in a new component.
- The optional gallery still builds when enabled.

## References

`docs/components/README.md` · `docs/research/studio-admin-inventory.md` · skill `upstream-maintenance`
