import { useForm, usePage } from '@inertiajs/react';
import { FormField, FormSection, PageContainer, PageHeader, ResourceForm } from '@/components/enterprise';
import { Input } from '@/components/ui/input';
import AppShell from '@/layouts/app-shell';
import { useI18n } from '@/studio/i18n';

type Account = { name: string; email: string; locale: string; timezone: string };

export default function Account({ account }: { account: Account }) {
    const { t } = useI18n();
    const { status } = usePage<{ status?: string }>().props;
    const profile = useForm({
        name: account.name,
        email: account.email,
        locale: account.locale,
        timezone: account.timezone,
        current_password: '',
    });
    const password = useForm({ current_password: '', password: '', password_confirmation: '' });
    const sessions = useForm({ password: '' });

    return (
        <AppShell title="Account">
            <PageContainer>
                <PageHeader
                    title={t('Account')}
                    description={t('Manage your contact details, preferences, password and sign-in sessions.')}
                />
                {status && (
                    <p role="status" className="rounded-md border bg-muted p-3 text-sm">
                        {t(status)}
                    </p>
                )}
                <div className="grid max-w-3xl gap-5">
                    <FormSection title={t('Profile')}>
                        <ResourceForm
                            processing={profile.processing}
                            onSubmit={(e) => {
                                e.preventDefault();
                                profile.patch('/settings/account', {
                                    onFinish: () => profile.reset('current_password'),
                                });
                            }}
                        >
                            <FormField id="profile-name" label={t('Name')} error={profile.errors.name}>
                                <Input
                                    id="profile-name"
                                    required
                                    value={profile.data.name}
                                    onChange={(e) => profile.setData('name', e.target.value)}
                                />
                            </FormField>
                            <FormField id="profile-email" label={t('Email')} error={profile.errors.email}>
                                <Input
                                    id="profile-email"
                                    required
                                    type="email"
                                    value={profile.data.email}
                                    onChange={(e) => profile.setData('email', e.target.value)}
                                />
                            </FormField>
                            <FormField id="profile-locale" label={t('Locale')} error={profile.errors.locale}>
                                <Input
                                    id="profile-locale"
                                    required
                                    value={profile.data.locale}
                                    placeholder="es-MX"
                                    onChange={(e) => profile.setData('locale', e.target.value)}
                                />
                            </FormField>
                            <FormField id="profile-timezone" label={t('Time zone')} error={profile.errors.timezone}>
                                <Input
                                    id="profile-timezone"
                                    required
                                    value={profile.data.timezone}
                                    placeholder="America/Matamoros"
                                    onChange={(e) => profile.setData('timezone', e.target.value)}
                                />
                            </FormField>
                            <FormField
                                id="profile-password"
                                label={t('Current password')}
                                error={profile.errors.current_password}
                            >
                                <Input
                                    id="profile-password"
                                    autoComplete="current-password"
                                    required
                                    type="password"
                                    value={profile.data.current_password}
                                    onChange={(e) => profile.setData('current_password', e.target.value)}
                                />
                            </FormField>
                        </ResourceForm>
                    </FormSection>
                    <FormSection title={t('Change password')}>
                        <ResourceForm
                            processing={password.processing}
                            submit={t('Update password')}
                            onSubmit={(e) => {
                                e.preventDefault();
                                password.put('/settings/password', { onFinish: () => password.reset() });
                            }}
                        >
                            <FormField
                                id="password-current"
                                label={t('Current password')}
                                error={password.errors.current_password}
                            >
                                <Input
                                    id="password-current"
                                    autoComplete="current-password"
                                    required
                                    type="password"
                                    value={password.data.current_password}
                                    onChange={(e) => password.setData('current_password', e.target.value)}
                                />
                            </FormField>
                            <FormField id="password-new" label={t('New password')} error={password.errors.password}>
                                <Input
                                    id="password-new"
                                    autoComplete="new-password"
                                    required
                                    type="password"
                                    value={password.data.password}
                                    onChange={(e) => password.setData('password', e.target.value)}
                                />
                            </FormField>
                            <FormField
                                id="password-new-confirm"
                                label={t('Confirm new password')}
                                error={password.errors.password_confirmation}
                            >
                                <Input
                                    id="password-new-confirm"
                                    autoComplete="new-password"
                                    required
                                    type="password"
                                    value={password.data.password_confirmation}
                                    onChange={(e) => password.setData('password_confirmation', e.target.value)}
                                />
                            </FormField>
                        </ResourceForm>
                    </FormSection>
                    <FormSection
                        title={t('Other sessions')}
                        description={t('Sign out your other devices and browsers while staying signed in here.')}
                    >
                        <ResourceForm
                            processing={sessions.processing}
                            submit={t('Sign out other sessions')}
                            onSubmit={(e) => {
                                e.preventDefault();
                                sessions.delete('/settings/sessions', { onFinish: () => sessions.reset() });
                            }}
                        >
                            <FormField
                                id="session-password"
                                label={t('Current password')}
                                error={sessions.errors.password}
                            >
                                <Input
                                    id="session-password"
                                    autoComplete="current-password"
                                    required
                                    type="password"
                                    value={sessions.data.password}
                                    onChange={(e) => sessions.setData('password', e.target.value)}
                                />
                            </FormField>
                        </ResourceForm>
                    </FormSection>
                </div>
            </PageContainer>
        </AppShell>
    );
}
