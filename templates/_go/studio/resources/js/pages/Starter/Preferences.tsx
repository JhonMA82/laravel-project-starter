import { useForm } from '@inertiajs/react';
import { FormField, FormSection, PageContainer, PageHeader, ResourceForm } from '@/components/enterprise';
import { Input } from '@/components/ui/input';
import AppShell from '@/layouts/app-shell';
import { useI18n } from '@/studio/i18n';

export default function Preferences({
    appearance,
}: {
    appearance: { theme: string; locale: string; timezone: string };
}) {
    const form = useForm(appearance);
    const { t } = useI18n();
    return (
        <AppShell title="Appearance">
            <PageContainer>
                <PageHeader title={t('Appearance')} />
                <FormSection title={t('Display and region')}>
                    <ResourceForm
                        processing={form.processing}
                        onSubmit={(event) => {
                            event.preventDefault();
                            form.patch('/settings/appearance');
                        }}
                    >
                        <FormField id="theme" label={t('Theme')} error={form.errors.theme}>
                            <select
                                id="theme"
                                className="rounded-md border bg-background px-3 py-2"
                                value={form.data.theme}
                                onChange={(event) => form.setData('theme', event.target.value)}
                            >
                                <option value="system">{t('System')}</option>
                                <option value="light">{t('Light')}</option>
                                <option value="dark">{t('Dark')}</option>
                            </select>
                        </FormField>
                        <FormField id="locale" label={t('Locale')} error={form.errors.locale}>
                            <select
                                id="locale"
                                className="rounded-md border bg-background px-3 py-2"
                                value={form.data.locale}
                                onChange={(event) => form.setData('locale', event.target.value)}
                            >
                                <option value="en">{t('English')}</option>
                                <option value="es">Español</option>
                                <option value="es-MX">Español (México)</option>
                            </select>
                        </FormField>
                        <FormField id="timezone" label={t('IANA time zone')} error={form.errors.timezone}>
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
