import { Head, useForm } from '@inertiajs/react';

import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import AppShell from '@/layouts/app-shell';
import { useI18n } from '@/studio/i18n';

export default function OrganizationInvite({ name, accept_url }: { name: string; accept_url: string }) {
    const { t } = useI18n();
    const form = useForm({});
    return (
        <AppShell title={t('Organization invitation')}>
            <Head title={t('Organization invitation')} />
            <Card className="max-w-lg">
                <CardHeader>
                    <CardTitle>{t('Join {name}', { name })}</CardTitle>
                    <CardDescription>{t('Accept the invitation to open this workspace.')}</CardDescription>
                </CardHeader>
                <CardContent>
                    <Button type="button" disabled={form.processing} onClick={() => form.post(accept_url)}>
                        {t('Accept invitation')}
                    </Button>
                </CardContent>
            </Card>
        </AppShell>
    );
}
