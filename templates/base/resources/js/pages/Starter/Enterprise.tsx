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
    const form = useForm({ title: '' });
    return (
        <AppShell title="Enterprise">
            <PageContainer>
                <PageHeader title="Enterprise" />
                <FormSection title="Report approvals">
                    <ResourceForm
                        processing={form.processing}
                        submit="Request approval"
                        onSubmit={(event) => {
                            event.preventDefault();
                            form.post('/enterprise/approvals', { preserveScroll: true, onSuccess: () => form.reset() });
                        }}
                    >
                        <FormField id="approval-title" label="Approval title" error={form.errors.title}>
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
                        empty="No approvals"
                        columns={[
                            { key: 'title', name: 'Request', render: (row) => row.title },
                            { key: 'status', name: 'Status', render: (row) => <StatusBadge>{row.status}</StatusBadge> },
                            {
                                key: 'actions',
                                name: 'Actions',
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
                                                Approve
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
                                                Reject
                                            </Button>
                                        </div>
                                    ),
                            },
                        ]}
                    />
                </FormSection>
                <FormSection title="Asynchronous exports">
                    {can_export && (
                        <Button variant="outline" onClick={() => router.post('/enterprise/exports')}>
                            Export documents
                        </Button>
                    )}
                    <DataTable
                        rows={reports}
                        getId={(row) => row.id}
                        columns={[
                            { key: 'resource', name: 'Resource', render: (row) => row.resource },
                            { key: 'status', name: 'Status', render: (row) => <StatusBadge>{row.status}</StatusBadge> },
                            {
                                key: 'rows',
                                name: 'Rows',
                                render: (row) =>
                                    row.row_count == null
                                        ? '—'
                                        : `${row.row_count}${row.truncated ? ' (limit reached)' : ''}`,
                            },
                            {
                                key: 'download',
                                name: 'Download',
                                render: (row) =>
                                    row.status === 'ready' && (
                                        <Button asChild size="sm" variant="outline">
                                            <a href={`/enterprise/exports/${row.id}/download`}>Download CSV</a>
                                        </Button>
                                    ),
                            },
                        ]}
                    />
                </FormSection>
                <FormSection title="Received webhooks">
                    <DataTable
                        rows={webhooks}
                        getId={(row) => `${row.token_id}/${row.event_id}`}
                        columns={[
                            { key: 'topic', name: 'Topic', render: (row) => row.topic },
                            { key: 'event', name: 'Event ID', render: (row) => row.event_id },
                            {
                                key: 'received',
                                name: 'Received',
                                render: (row) => new Date(row.received_at).toLocaleString(),
                            },
                        ]}
                    />
                </FormSection>
            </PageContainer>
        </AppShell>
    );
}
