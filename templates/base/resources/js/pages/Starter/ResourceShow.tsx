import { Link, router } from '@inertiajs/react';
import { useState } from 'react';
import { ConfirmDialog, PageContainer, PageHeader, ResourceDetail } from '@/components/enterprise';
import { display, type Resource, type Row } from '@/components/resources/types';
import { Button } from '@/components/ui/button';
import AppShell from '@/layouts/app-shell';
import { useI18n } from '@/studio/i18n';

export default function ResourceShow({ resource, record }: { resource: Resource; record: Row }) {
    const { t } = useI18n();
    const [confirming, setConfirming] = useState(false);
    const path = `${resource.path}/${record.id}`;
    return (
        <AppShell title={t(resource.label)}>
            <PageContainer>
                <PageHeader
                    title={display(record[resource.fields[0]?.name ?? 'id'])}
                    description={t('Record #{id}', { id: record.id })}
                    actions={
                        <>
                            <Button asChild variant="outline">
                                <Link href={resource.path}>{t('Back to list')}</Link>
                            </Button>
                            {resource.can_update && (
                                <Button asChild>
                                    <Link href={`${path}/edit`}>{t('Edit')}</Link>
                                </Button>
                            )}
                            {resource.can_delete && (
                                <Button variant="destructive" onClick={() => setConfirming(true)}>
                                    {t('Delete')}
                                </Button>
                            )}
                        </>
                    }
                />
                <ResourceDetail
                    values={resource.fields.map((field) => ({
                        label: t(field.label),
                        value: display(record[field.name]),
                    }))}
                />
                <ConfirmDialog
                    open={confirming}
                    setOpen={setConfirming}
                    title={t('Delete this record?')}
                    onConfirm={() => router.delete(path)}
                />
            </PageContainer>
        </AppShell>
    );
}
