import { useForm } from '@inertiajs/react';
import { FormField, FormSection, PageContainer, PageHeader, ResourceForm } from '@/components/enterprise';
import { Input } from '@/components/ui/input';
import AppShell from '@/layouts/app-shell';

export default function Preferences({
    appearance,
}: {
    appearance: { theme: string; locale: string; timezone: string };
}) {
    const form = useForm(appearance);
    return (
        <AppShell title="Appearance">
            <PageContainer>
                <PageHeader title="Appearance" />
                <FormSection title="Display and region">
                    <ResourceForm
                        processing={form.processing}
                        onSubmit={(event) => {
                            event.preventDefault();
                            form.patch('/settings/appearance');
                        }}
                    >
                        <FormField id="theme" label="Theme" error={form.errors.theme}>
                            <select
                                id="theme"
                                className="rounded-md border bg-background px-3 py-2"
                                value={form.data.theme}
                                onChange={(event) => form.setData('theme', event.target.value)}
                            >
                                <option value="system">System</option>
                                <option value="light">Light</option>
                                <option value="dark">Dark</option>
                            </select>
                        </FormField>
                        <FormField id="locale" label="Locale" error={form.errors.locale}>
                            <select
                                id="locale"
                                className="rounded-md border bg-background px-3 py-2"
                                value={form.data.locale}
                                onChange={(event) => form.setData('locale', event.target.value)}
                            >
                                <option value="en">English</option>
                                <option value="es">Español</option>
                                <option value="es-MX">Español (México)</option>
                            </select>
                        </FormField>
                        <FormField id="timezone" label="IANA time zone" error={form.errors.timezone}>
                            <Input
                                id="timezone"
                                value={form.data.timezone}
                                onChange={(event) => form.setData('timezone', event.target.value)}
                                placeholder="America/Matamoros"
                            />
                        </FormField>
                    </ResourceForm>
                </FormSection>
            </PageContainer>
        </AppShell>
    );
}
