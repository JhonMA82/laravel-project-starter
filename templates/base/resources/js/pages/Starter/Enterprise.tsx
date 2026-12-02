import { router, useForm } from '@inertiajs/react';
import {
    DataTable,
    FormField,
    FormSection,
    PageContainer,
    PageHeader,
    ResourceForm,
    StatusBadge,
} from '@/components/enterprise';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import AppShell from '@/layouts/app-shell';
import { useI18n } from '@/studio/i18n';

type Approval = { id: string; title: string; status: string };
type Report = { id: string; resource: string; status: string; row_count: number | null; truncated: boolean };
type Webhook = { token_id: string; event_id: string; topic: string; received_at: string };

export default function Enterprise({
    approvals,
    exports: reports,
    webhooks,
    can_approve,
    can_export,
}: {
    approvals: Approval[];
    exports: Report[];
    webhooks: Webhook[];
    can_approve: boolean;
    can_export: boolean;
}) {
    const { t, formatDate, formatNumber } = useI18n();
    const form = useForm({ title: '' });
    return (
        <AppShell title="Enterprise">
            <PageContainer>
                <PageHeader title={t('Enterprise')} />
                <FormSection title={t('Report approvals')}>
                    <ResourceForm
                        processing={form.processing}
                        submit={t('Request approval')}
                        onSubmit={(event) => {
                            event.preventDefault();
                            form.post('/enterprise/approvals', { preserveScroll: true, onSuccess: () => form.reset() });
                        }}
                    >
                        <FormField id="approval-title" label={t('Approval title')} error={form.errors.title}>
                            <Input
                                id="approval-title"
                                value={form.data.title}
                                required
                                onChange={(event) => form.setData('title', event.target.value)}
                            />
                        </FormField>
                    </ResourceForm>
                    <DataTable
                        rows={approvals}
                        getId={(row) => row.id}
                        empty={t('No approvals')}
                        columns={[
                            { key: 'title', name: t('Request'), render: (row) => row.title },
                            {
                                key: 'status',
                                name: t('Status'),
                                render: (row) => <StatusBadge>{row.status}</StatusBadge>,
                            },
                            {
                                key: 'actions',
                                name: t('Actions'),
                                render: (row) =>
                                    can_approve &&
                                    row.status === 'waiting' && (
                                        <div className="flex flex-wrap gap-2">
                                            <Button
                                                size="sm"
                                                onClick={() =>
                                                    router.post(`/enterprise/approvals/${row.id}/decision`, {
                                                        decision: 'approved',
                                                    })
                                                }
                                            >
                                                {t('Approve')}
                                            </Button>
                                            <Button
                                                size="sm"
                                                variant="outline"
                                                onClick={() =>
                                                    router.post(`/enterprise/approvals/${row.id}/decision`, {
                                                        decision: 'rejected',
                                                    })
                                                }
                                            >
                                                {t('Reject')}
                                            </Button>
                                        </div>
                                    ),
                            },
                        ]}
                    />
                </FormSection>
                <FormSection title={t('Asynchronous exports')}>
                    {can_export && (
                        <Button variant="outline" onClick={() => router.post('/enterprise/exports')}>
                            {t('Export documents')}
                        </Button>
                    )}
                    <DataTable
                        rows={reports}
                        getId={(row) => row.id}
                        columns={[
                            { key: 'resource', name: t('Resource'), render: (row) => row.resource },
                            {
                                key: 'status',
                                name: t('Status'),
                                render: (row) => <StatusBadge>{row.status}</StatusBadge>,
                            },
                            {
                                key: 'rows',
                                name: t('Rows'),
                                render: (row) =>
                                    row.row_count == null
                                        ? '—'
                                        : `${formatNumber(row.row_count)}${row.truncated ? ` ${t('(limit reached)')}` : ''}`,
                            },
                            {
                                key: 'download',
                                name: t('Download'),
                                render: (row) =>
                                    row.status === 'ready' && (
                                        <Button asChild size="sm" variant="outline">
                                            <a href={`/enterprise/exports/${row.id}/download`}>{t('Download CSV')}</a>
                                        </Button>
                                    ),
                            },
                        ]}
                    />
                </FormSection>
                <FormSection title={t('Received webhooks')}>
                    <DataTable
                        rows={webhooks}
                        getId={(row) => `${row.token_id}/${row.event_id}`}
                        columns={[
                            { key: 'topic', name: t('Topic'), render: (row) => row.topic },
                            { key: 'event', name: t('Event ID'), render: (row) => row.event_id },
                            {
                                key: 'received',
                                name: t('Received'),
                                render: (row) =>
                                    formatDate(row.received_at, { dateStyle: 'medium', timeStyle: 'short' }),
                            },
                        ]}
                    />
                </FormSection>
            </PageContainer>
        </AppShell>
    );
}
