import { Link, router, useForm } from '@inertiajs/react';
import { useState } from 'react';
import {
    ConfirmDialog,
    DataTable,
    EmptyState,
    FormField,
    PageContainer,
    PageHeader,
    ResourceDetail,
    ResourceForm,
    StatusBadge,
} from '@/components/enterprise';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import AppShell from '@/layouts/app-shell';

type Supplier = { id: number; name: string; email: string; status: string; notes?: string | null };
type Contact = { id: number; name: string; email: string; role?: string | null };
type Document = {
    id: string;
    filename: string;
    mime: string;
    size_bytes: number;
    status: string;
    created_at: string;
};

type Props = {
    supplier: Supplier;
    contacts: Contact[];
    files: Document[];
    can_update: boolean;
    can_create_contact: boolean;
    can_upload: boolean;
};

export default function SupplierWorkspace({
    supplier,
    contacts,
    files,
    can_update,
    can_create_contact,
    can_upload,
}: Props) {
    const base = `/procurement/suppliers/${supplier.id}`;
    const [confirming, setConfirming] = useState(false);
    const contactForm = useForm({ name: '', email: '', role: '' });
    const uploadForm = useForm<{ file: File | null }>({ file: null });

    return (
        <AppShell title={supplier.name}>
            <PageContainer>
                <PageHeader
                    title={supplier.name}
                    description={`Supplier #${supplier.id}`}
                    actions={
                        <>
                            <Button asChild variant="outline">
                                <Link href="/procurement/suppliers">Back to suppliers</Link>
                            </Button>
                            <Button asChild variant="outline">
                                <Link href={`${base}/workspace`}>Workspace</Link>
                            </Button>
                            {can_update && (
                                <Button asChild>
                                    <Link href={`${base}/edit`}>Edit supplier</Link>
                                </Button>
                            )}
                        </>
                    }
                />

                <section className="grid gap-4 lg:grid-cols-[minmax(0,2fr)_minmax(0,1fr)]">
                    <div className="rounded-lg border p-4">
                        <h2 className="mb-3 font-semibold">Supplier details</h2>
                        <ResourceDetail
                            values={[
                                { label: 'Email', value: supplier.email },
                                { label: 'Status', value: <StatusBadge>{supplier.status}</StatusBadge> },
                                { label: 'Notes', value: supplier.notes || '—' },
                            ]}
                        />
                        <div className="mt-4 flex flex-wrap gap-2">
                            {can_update &&
                                (supplier.status === 'suspended' ? (
                                    <Button
                                        onClick={() =>
                                            router.post(
                                                `${base}/status`,
                                                { status: 'active' },
                                                { preserveScroll: true },
                                            )
                                        }
                                    >
                                        Reactivate supplier
                                    </Button>
                                ) : (
                                    <Button variant="destructive" onClick={() => setConfirming(true)}>
                                        Suspend supplier
                                    </Button>
                                ))}
                            <Button asChild variant="outline">
                                <Link href={`/audit?resource=procurement.suppliers&resource_id=${supplier.id}`}>
                                    View audit
                                </Link>
                            </Button>
                        </div>
                    </div>

                    <div className="rounded-lg border p-4">
                        <h2 className="mb-3 font-semibold">Documents</h2>
                        {files.length ? (
                            <ul className="divide-y text-sm">
                                {files.map((file) => (
                                    <li
                                        key={file.id}
                                        className="flex flex-wrap items-center justify-between gap-2 py-2"
                                    >
                                        <span className="min-w-0 break-all">
                                            {file.filename}{' '}
                                            <span className="text-muted-foreground">({file.status})</span>
                                        </span>
                                        <a className="underline" href={`${base}/documents/${file.id}/download`}>
                                            Download
                                        </a>
                                    </li>
                                ))}
                            </ul>
                        ) : (
                            <EmptyState title="No documents yet" />
                        )}
                        {can_upload && (
                            <ResourceForm
                                processing={uploadForm.processing}
                                submit="Upload document"
                                onSubmit={(event) => {
                                    event.preventDefault();
                                    uploadForm.post(`${base}/documents`, {
                                        forceFormData: true,
                                        onSuccess: () => uploadForm.reset(),
                                    });
                                }}
                            >
                                <FormField id="supplier-document" label="Private document">
                                    <Input
                                        id="supplier-document"
                                        type="file"
                                        accept="application/pdf,image/png,image/jpeg,image/webp"
                                        onChange={(event) =>
                                            uploadForm.setData('file', event.target.files?.[0] ?? null)
                                        }
                                    />
                                </FormField>
                            </ResourceForm>
                        )}
                    </div>
                </section>

                <section className="grid gap-3">
                    <h2 className="font-semibold">Contacts</h2>
                    <DataTable
                        rows={contacts}
                        getId={(contact) => String(contact.id)}
                        empty="No contacts yet"
                        columns={[
                            { key: 'name', name: 'Name', render: (contact) => contact.name },
                            { key: 'email', name: 'Email', render: (contact) => contact.email },
                            { key: 'role', name: 'Role', render: (contact) => contact.role || '—' },
                        ]}
                    />
                    {can_create_contact && (
                        <ResourceForm
                            processing={contactForm.processing}
                            submit="Add contact"
                            onSubmit={(event) => {
                                event.preventDefault();
                                contactForm.post(`${base}/contacts`, {
                                    preserveScroll: true,
                                    onSuccess: () => contactForm.reset(),
                                });
                            }}
                        >
                            <div className="grid gap-3 sm:grid-cols-3">
                                <FormField id="contact-name" label="Name" error={contactForm.errors.name}>
                                    <Input
                                        id="contact-name"
                                        value={contactForm.data.name}
                                        onChange={(event) => contactForm.setData('name', event.target.value)}
                                    />
                                </FormField>
                                <FormField id="contact-email" label="Email" error={contactForm.errors.email}>
                                    <Input
                                        id="contact-email"
                                        type="email"
                                        value={contactForm.data.email}
                                        onChange={(event) => contactForm.setData('email', event.target.value)}
                                    />
                                </FormField>
                                <FormField id="contact-role" label="Role" error={contactForm.errors.role}>
                                    <Input
                                        id="contact-role"
                                        value={contactForm.data.role}
                                        onChange={(event) => contactForm.setData('role', event.target.value)}
                                    />
                                </FormField>
                            </div>
                        </ResourceForm>
                    )}
                </section>

                <ConfirmDialog
                    open={confirming}
                    setOpen={setConfirming}
                    title="Suspend this supplier?"
                    description="The supplier remains stored but cannot be approved for new orders."
                    onConfirm={() => {
                        setConfirming(false);
                        router.post(`${base}/status`, { status: 'suspended' }, { preserveScroll: true });
                    }}
                />
            </PageContainer>
        </AppShell>
    );
}
