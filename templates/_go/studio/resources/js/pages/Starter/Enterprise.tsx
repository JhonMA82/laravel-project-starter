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
type Endpoint = { id: number; url: string; active: boolean };
type Delivery = { id: number; topic: string; status: string; attempts: number };

export default function Enterprise({
    approvals,
    exports: reports,
    webhooks,
    endpoints,
    deliveries,
    can_approve,
    can_export,
    can_manage_webhooks,
    webhook_secret,
    webhook_notice,
}: {
    approvals: Approval[];
    exports: Report[];
    webhooks: Webhook[];
    endpoints: Endpoint[];
    deliveries: Delivery[];
    can_approve: boolean;
    can_export: boolean;
    can_manage_webhooks: boolean;
    webhook_secret: string | null;
    webhook_notice: string | null;
}) {
    const { t, formatDate, formatNumber } = useI18n();
    const form = useForm({ title: '' });
    const endpoint = useForm({ url: '' });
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
                <FormSection title={t('Outgoing webhooks')}>
                    {can_manage_webhooks && (
                        <ResourceForm
                            processing={endpoint.processing}
                            submit={t('Register endpoint')}
                            onSubmit={(event) => {
                                event.preventDefault();
                                endpoint.post('/enterprise/webhooks', {
                                    preserveScroll: true,
                                    onSuccess: () => endpoint.reset(),
                                });
                            }}
                        >
                            <FormField id="endpoint-url" label={t('Endpoint URL')} error={endpoint.errors.url}>
                                <Input
                                    id="endpoint-url"
                                    type="url"
                                    required
                                    maxLength={512}
                                    value={endpoint.data.url}
                                    placeholder="https://example.com/webhooks"
                                    onChange={(event) => endpoint.setData('url', event.target.value)}
                                />
                            </FormField>
                        </ResourceForm>
                    )}
                    {webhook_notice && <p role="status">{webhook_notice}</p>}
                    {webhook_secret && (
                        <div className="grid gap-2 rounded-lg bg-muted p-3">
                            <span className="text-sm font-medium">{t('Signing secret (shown once)')}</span>
                            <Input readOnly value={webhook_secret} onFocus={(event) => event.target.select()} />
                        </div>
                    )}
                    <DataTable
                        rows={endpoints}
                        getId={(row) => String(row.id)}
                        empty={t('No outgoing endpoints')}
                        columns={[
                            { key: 'url', name: t('Endpoint'), render: (row) => row.url },
                            {
                                key: 'status',
                                name: t('Status'),
                                render: (row) => <StatusBadge>{row.active ? t('Active') : t('Inactive')}</StatusBadge>,
                            },
                            {
                                key: 'actions',
                                name: t('Actions'),
                                render: (row) =>
                                    can_manage_webhooks && (
                                        <Button
                                            variant="ghost"
                                            size="sm"
                                            onClick={() => router.delete(`/enterprise/webhooks/${row.id}`)}
                                        >
                                            {t('Remove')}
                                        </Button>
                                    ),
                            },
                        ]}
                    />
                    <DataTable
                        rows={deliveries}
                        getId={(row) => String(row.id)}
                        empty={t('No deliveries yet')}
                        columns={[
                            { key: 'topic', name: t('Topic'), render: (row) => row.topic },
                            { key: 'status', name: t('Status'), render: (row) => <StatusBadge>{row.status}</StatusBadge> },
                            { key: 'attempts', name: t('Attempts'), render: (row) => formatNumber(row.attempts) },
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
