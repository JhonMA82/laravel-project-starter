import { Link, useForm } from '@inertiajs/react';
import {
    FormErrors,
    FormField,
    FormSection,
    PageContainer,
    PageHeader,
    ResourceForm as Form,
    UnsavedChangesGuard,
} from '@/components/enterprise';
import { optionLabel, type Field, type Resource, type Row } from '@/components/resources/types';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Textarea } from '@/components/ui/textarea';
import AppShell from '@/layouts/app-shell';
import { useI18n } from '@/studio/i18n';

function initial(field: Field, value: Row[string] | undefined) {
    if (field.kind === 'datetime' && typeof value === 'string') return value.slice(0, 16);
    return value == null ? '' : String(value);
}

export default function ResourceForm({ resource, record }: { resource: Resource; record?: Row | null }) {
    const { t } = useI18n();
    const form = useForm<Record<string, string>>(
        Object.fromEntries(resource.fields.map((field) => [field.name, initial(field, record?.[field.name])])),
    );
    const title = t(record ? 'Edit record' : 'Create record');
    return (
        <AppShell title={title} breadcrumbs={[{ label: t(resource.label), href: resource.path }, { label: title }]}>
            <PageContainer>
                <PageHeader
                    title={title}
                    description={resource.label}
                    actions={
                        <Button asChild variant="outline">
                            <Link href={resource.path}>{t('Back to list')}</Link>
                        </Button>
                    }
                />
                <FormSection title={t('Record details')}>
                    <Form
                        processing={form.processing}
                        onSubmit={(event) => {
                            event.preventDefault();
                            form.transform((data) =>
                                Object.fromEntries(
                                    resource.fields.map((field) => {
                                        const value = data[field.name] ?? '';
                                        return [
                                            field.name,
                                            field.kind === 'datetime' && value ? `${value}:00Z` : value,
                                        ];
                                    }),
                                ),
                            );
                            if (record) form.put(`${resource.path}/${record.id}`);
                            else form.post(resource.path);
                        }}
                    >
                        <UnsavedChangesGuard dirty={form.isDirty && !form.processing} />
                        <FormErrors errors={form.errors} />
                        {resource.fields.map((field) => {
                            const id = `field-${field.name}`;
                            const value = form.data[field.name] ?? '';
                            const onChange = (
                                event: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement | HTMLSelectElement>,
                            ) => form.setData(field.name, event.target.value);
                            const options = field.kind === 'boolean' ? ['true', 'false'] : field.options;
                            const type =
                                { email: 'email', date: 'date', datetime: 'datetime-local' }[
                                    field.kind as 'email' | 'date' | 'datetime'
                                ] ?? 'text';
                            return (
                                <FormField
                                    key={field.name}
                                    id={id}
                                    label={
                                        field.kind === 'datetime'
                                            ? t('{label} (UTC)', { label: t(field.label) })
                                            : t(field.label)
                                    }
                                    error={form.errors[field.name]}
                                >
                                    {field.kind === 'enum' || field.kind === 'boolean' ? (
                                        <select
                                            id={id}
                                            required={field.required}
                                            className="w-full rounded-md border bg-background px-3 py-2 text-sm"
                                            value={value}
                                            onChange={onChange}
                                        >
                                            <option value="">{t('Select…')}</option>
                                            {options.map((option) => (
                                                <option value={option} key={option}>
                                                    {option === 'true'
                                                        ? t('Yes')
                                                        : option === 'false'
                                                          ? t('No')
                                                          : t(optionLabel(option))}
                                                </option>
                                            ))}
                                        </select>
                                    ) : field.kind === 'json' || field.kind === 'text' ? (
                                        <Textarea id={id} value={value} required={field.required} onChange={onChange} />
                                    ) : (
                                        <Input
                                            id={id}
                                            type={type}
                                            value={value}
                                            required={field.required}
                                            onChange={onChange}
                                            inputMode={
                                                field.kind === 'decimal'
                                                    ? 'decimal'
                                                    : ['integer', 'relation'].includes(field.kind)
                                                      ? 'numeric'
                                                      : undefined
                                            }
                                        />
                                    )}
                                </FormField>
                            );
                        })}
                    </Form>
                </FormSection>
            </PageContainer>
        </AppShell>
    );
}
