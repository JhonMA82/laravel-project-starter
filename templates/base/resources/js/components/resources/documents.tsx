import { router, useForm } from '@inertiajs/react';
import { useState } from 'react';
import { ConfirmDialog, DataTable, FileUploader, FormErrors, ResourceForm, StatusBadge } from '@/components/enterprise';
import { Button } from '@/components/ui/button';

export type DocumentRecord = {
    id: string;
    filename: string;
    mime: string;
    size_bytes: number;
    status: 'pending' | 'ready' | 'deleting' | 'failed';
};

export function UploadDocument({ path }: { path: string }) {
    const form = useForm<{ file: File | null }>({ file: null });
    return (
        <ResourceForm
            submit="Upload document"
            processing={form.processing}
            onSubmit={(event) => {
                event.preventDefault();
                form.post(path, { preserveScroll: true, onSuccess: () => form.reset() });
            }}
        >
            <FileUploader
                accept=".pdf,.png,.jpg,.jpeg,.webp"
                onChange={(files) => form.setData('file', files[0] ?? null)}
            />
            {form.progress && (
                <progress aria-label="Uploading document" max={100} value={form.progress.percentage ?? 0} />
            )}
            <FormErrors errors={form.errors} />
        </ResourceForm>
    );
}

export function DocumentTable({ rows, path, editable }: { rows: DocumentRecord[]; path: string; editable: boolean }) {
    const [removing, setRemoving] = useState<string>();
    return (
        <>
            <DataTable
                rows={rows}
                getId={(row) => row.id}
                empty="No documents"
                columns={[
                    {
                        key: 'filename',
                        name: 'File',
                        render: (row) => <span className="break-all">{row.filename}</span>,
                    },
                    { key: 'size', name: 'Size', render: (row) => `${Math.ceil(row.size_bytes / 1024)} KB` },
                    {
                        key: 'status',
                        name: 'Status',
                        render: (row) => (
                            <StatusBadge tone={row.status === 'ready' ? 'success' : 'neutral'}>
                                {row.status}
                            </StatusBadge>
                        ),
                    },
                    {
                        key: 'actions',
                        name: 'Actions',
                        render: (row) => (
                            <div className="flex flex-wrap gap-2">
                                {row.status === 'ready' && (
                                    <Button asChild variant="outline" size="sm">
                                        <a href={`${path}/${row.id}${path === '/documents' ? '/download' : ''}`}>
                                            Download
                                        </a>
                                    </Button>
                                )}
                                {editable && row.status !== 'deleting' && (
                                    <Button variant="ghost" size="sm" onClick={() => setRemoving(row.id)}>
                                        Remove
                                    </Button>
                                )}
                            </div>
                        ),
                    },
                ]}
            />
            <ConfirmDialog
                open={!!removing}
                setOpen={(open) => {
                    if (!open) setRemoving(undefined);
                }}
                title="Remove this document?"
                onConfirm={() => {
                    if (removing) router.delete(`${path}/${removing}`, { preserveScroll: true });
                }}
            />
        </>
    );
}
