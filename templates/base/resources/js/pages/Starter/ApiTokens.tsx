import { router } from '@inertiajs/react';
import { useState } from 'react';
import {
    ConfirmDialog,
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

type Token = { id: string; label: string; purpose: string; expires_at: string; revoked_at: string | null };

function xsrf() {
    const cookie = document.cookie.split('; ').find((entry) => entry.startsWith('XSRF-TOKEN='));
    return cookie ? decodeURIComponent(cookie.slice('XSRF-TOKEN='.length)) : '';
}

export default function ApiTokens({ tokens, webhooks_enabled }: { tokens: Token[]; webhooks_enabled: boolean }) {
    const [label, setLabel] = useState('');
    const [purpose, setPurpose] = useState('documents.read');
    const [credential, setCredential] = useState('');
    const [failed, setFailed] = useState(false);
    const [processing, setProcessing] = useState(false);
    const [revoke, setRevoke] = useState<string>();
    async function issue() {
        setProcessing(true);
        setFailed(false);
        setCredential('');
        try {
            const result = await fetch('/settings/api-tokens', {
                method: 'POST',
                credentials: 'same-origin',
                headers: { accept: 'application/json', 'content-type': 'application/json', 'x-xsrf-token': xsrf() },
                body: JSON.stringify({ label, purpose }),
            });
            if (!result.ok) {
                setFailed(true);
                return;
            }
            const data = (await result.json()) as { credential: string; id: string; purpose: string };
            setCredential(
                data.purpose === 'webhook'
                    ? `Endpoint /api/v1/webhooks/${data.id}\nSigning key ${data.credential}`
                    : data.credential,
            );
            setLabel('');
            router.reload({ only: ['tokens'] });
        } catch {
            setFailed(true);
        } finally {
            setProcessing(false);
        }
    }
    return (
        <AppShell title="API tokens">
            <PageContainer>
                <PageHeader title="API tokens" />
                <FormSection title="Issue a credential">
                    <ResourceForm
                        processing={processing}
                        submit="Issue credential"
                        onSubmit={(event) => {
                            event.preventDefault();
                            void issue();
                        }}
                    >
                        <FormField id="api-label" label="Label">
                            <Input
                                id="api-label"
                                required
                                maxLength={100}
                                value={label}
                                onChange={(event) => setLabel(event.target.value)}
                            />
                        </FormField>
                        <FormField id="api-purpose" label="Purpose">
                            <select
                                id="api-purpose"
                                className="rounded-md border bg-background p-2"
                                value={purpose}
                                onChange={(event) => setPurpose(event.target.value)}
                            >
                                <option value="documents.read">Read documents</option>
                                {webhooks_enabled && <option value="webhook">Receive signed webhooks</option>}
                            </select>
                        </FormField>
                        {failed && (
                            <p role="alert" className="text-sm text-destructive">
                                The credential could not be issued.
                            </p>
                        )}
                        {credential && (
                            <div role="status" className="rounded-md border p-3">
                                <p className="text-sm">Copy this credential now. It is shown once.</p>
                                <pre className="my-2 overflow-auto whitespace-pre-wrap break-all text-sm">
                                    {credential}
                                </pre>
                                <Button type="button" variant="outline" onClick={() => setCredential('')}>
                                    Dismiss
                                </Button>
                            </div>
                        )}
                    </ResourceForm>
                </FormSection>
                <DataTable
                    rows={tokens}
                    getId={(row) => row.id}
                    columns={[
                        { key: 'label', name: 'Label', render: (row) => row.label },
                        { key: 'purpose', name: 'Purpose', render: (row) => row.purpose },
                        {
                            key: 'lifecycle',
                            name: 'Status',
                            render: (row) => (
                                <StatusBadge>
                                    {row.revoked_at
                                        ? 'Revoked'
                                        : `Expires ${new Date(row.expires_at).toLocaleDateString()}`}
                                </StatusBadge>
                            ),
                        },
                        {
                            key: 'revoke',
                            name: 'Actions',
                            render: (row) =>
                                !row.revoked_at && (
                                    <Button variant="destructive" size="sm" onClick={() => setRevoke(row.id)}>
                                        Revoke
                                    </Button>
                                ),
                        },
                    ]}
                />
                <ConfirmDialog
                    open={!!revoke}
                    setOpen={(open) => {
                        if (!open) setRevoke(undefined);
                    }}
                    title="Revoke this credential?"
                    onConfirm={() => {
                        if (revoke) router.delete(`/settings/api-tokens/${revoke}`);
                    }}
                />
            </PageContainer>
        </AppShell>
    );
}
