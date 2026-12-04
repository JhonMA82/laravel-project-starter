---
name: forms
description: Build validated Inertia forms with shared field components, server-side errors and safe file uploads. Use for create/edit screens and settings; not for read-only lists.
---

# Forms

## Components

`resources/js/components/forms/form.tsx`: `ResourceForm`, `FormField`, `FormSection`, `FormErrors`,
`SearchInput`, `DateRangePicker`, `Combobox`, `MultiSelect`, `FileUploader`, `UnsavedChangesGuard`.

## Pattern

```tsx
const form = useForm({ name: '' });
<ResourceForm processing={form.processing} onSubmit={(e) => { e.preventDefault(); form.post('/suppliers'); }}>
  <FormErrors errors={form.errors} />
  <FormField id="name" label={t('Name')} error={form.errors.name}>
    <Input id="name" value={form.data.name} onChange={(e) => form.setData('name', e.target.value)} />
  </FormField>
</ResourceForm>
```

- The Rust handler validates with `#[laravel::input]`; the browser `required` attribute is only a
  convenience.
- `FormField` links the error message to the input; do not render duplicate errors.
- Use `form.patch`/`form.put` for updates, never a raw fetch.
- Show `processing` on the submit button and disable it.
- Files: `multipart` is handled by Inertia; validate type and size on the server, and authorize
  download separately.
- Dirty forms use `UnsavedChangesGuard`; it hooks `beforeunload` and Inertia navigation.

## Server errors

`InvalidInput` returns field errors for web requests and 422 JSON for API requests. Map them to the
same field names the form uses. Do not throw a generic 500 for a validation failure.

## Acceptance

- Invalid input renders an accessible error next to the field.
- Duplicate submit is prevented while processing.
- A file upload with a wrong type/size is rejected by the server.
- `npm run types:check` and the browser form path pass.

## References

`docs/architecture/README.md` · `src/starter/account.rs` · `tests/e2e/account.spec.ts`
