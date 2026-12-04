import { Link, router, useForm } from '@inertiajs/react';
import { useState } from 'react';
import {
    ActivityTimeline,
    ConfirmDialog,
    DataTable,
    FormField,
    FormSection,
    PageContainer,
    PageHeader,
    ResourceDetail,
    ResourceForm,
    SectionHeader,
} from '@/components/enterprise';
import { DocumentTable, UploadDocument, type DocumentRecord } from '@/components/resources/documents';
import { optionLabel } from '@/components/resources/types';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import AppShell from '@/layouts/app-shell';
import { useI18n } from '@/studio/i18n';

type Contact = { id: number; name: string; email: string };

function ContactEditor({ path, contact, finish }: { path: string; contact?: Contact; finish: () => void }) {
    const { t } = useI18n();
    const form = useForm({ name: contact?.name ?? '', email: contact?.email ?? '' });
    return (
        <ResourceForm
            processing={form.processing}
            submit={contact ? t('Save contact') : t('Add contact')}
            onSubmit={(event) => {
                event.preventDefault();
                const options = {
                    preserveScroll: true,
                    onSuccess: () => {
                        form.reset();
                        finish();
                    },
                };
                if (contact) form.patch(`${path}/${contact.id}`, options);
                else form.post(path, options);
            }}
        >
            <FormField id="contact-name" label={t('Contact name')} error={form.errors.name}>
                <Input
                    id="contact-name"
                    value={form.data.name}
                    required
                    onChange={(event) => form.setData('name', event.target.value)}
                />
            </FormField>
            <FormField id="contact-email" label={t('Contact email')} error={form.errors.email}>
                <Input
                    id="contact-email"
                    type="email"
                    value={form.data.email}
                    required
                    onChange={(event) => form.setData('email', event.target.value)}
                />
            </FormField>
            {contact && (
                <Button type="button" variant="outline" onClick={finish}>
                    {t('Cancel')}
                </Button>
            )}
        </ResourceForm>
    );
}

export default function Customer({
    customer,
    contacts,
    files,
    history,
    can_update,
    can_attach,
    can_remove_file,
    can_delete,
}: {
    customer: { id: number; name: string; email: string; status: string };
    contacts: Contact[];
    files: DocumentRecord[];
    history: { action: string; occurred_at: string }[];
    can_update: boolean;
    can_attach: boolean;
    can_remove_file: boolean;
    can_delete: boolean;
}) {
    const { t } = useI18n();
    const [editing, setEditing] = useState<Contact>();
    const [deleting, setDeleting] = useState<string>();
    const path = `/customers/${customer.id}`;
    return (
        <AppShell
            title={customer.name}
            breadcrumbs={[{ label: t('Customers'), href: '/customers' }, { label: customer.name }]}
        >
            <PageContainer>
                <PageHeader
                    title={customer.name}
                    actions={
                        <>
                            <Button asChild variant="outline">
                                <Link href="/customers">{t('Back to list')}</Link>
                            </Button>
                            {can_update && (
                                <Button asChild>
                                    <Link href={`${path}/edit`}>{t('Edit')}</Link>
                                </Button>
                            )}
                            {can_delete && (
                                <Button variant="destructive" onClick={() => setDeleting(path)}>
                                    {t('Delete')}
                                </Button>
                            )}
                        </>
                    }
                />
                <ResourceDetail
                    values={[
                        { label: t('Email'), value: customer.email },
                        { label: t('Status'), value: optionLabel(customer.status) },
                    ]}
                />
                <FormSection title={t('Contacts')}>
                    <DataTable
                        rows={contacts}
                        getId={(row) => String(row.id)}
                        empty={t('No contacts')}
                        columns={[
                            { key: 'name', name: t('Name'), render: (row) => row.name },
                            { key: 'email', name: t('Email'), render: (row) => row.email },
                            ...(can_update
                                ? [
                                      {
                                          key: 'actions',
                                          name: t('Actions'),
                                          render: (row: Contact) => (
                                              <div className="flex flex-wrap gap-2">
                                                  <Button size="sm" variant="outline" onClick={() => setEditing(row)}>
                                                      {t('Edit contact')}
                                                  </Button>
                                                  <Button
                                                      size="sm"
                                                      variant="ghost"
                                                      onClick={() => setDeleting(`${path}/contacts/${row.id}`)}
                                                  >
                                                      {t('Remove contact')}
                                                  </Button>
                                              </div>
                                          ),
                                      },
                                  ]
                                : []),
                        ]}
                    />
                    {can_update && (
                        <ContactEditor
                            key={editing?.id ?? 'new'}
                            path={`${path}/contacts`}
                            contact={editing}
                            finish={() => setEditing(undefined)}
                        />
                    )}
                </FormSection>
                {(files.length > 0 || can_attach) && (
                    <FormSection title={t('Documents')}>
                        <DocumentTable rows={files} path={`${path}/documents`} editable={can_remove_file} />
                        {can_attach && <UploadDocument path={`${path}/documents`} />}
                    </FormSection>
                )}
                <SectionHeader title={t('Activity')} />
                <ActivityTimeline
                    items={history.map(({ action, occurred_at }) => ({
                        action,
                        resource: 'Customer',
                        created_at: occurred_at,
                    }))}
                />
                <ConfirmDialog
                    open={!!deleting}
                    setOpen={(open) => {
                        if (!open) setDeleting(undefined);
                    }}
                    title={t('Delete this record?')}
                    onConfirm={() => {
                        if (deleting) router.delete(deleting, { preserveScroll: true });
                    }}
                />
            </PageContainer>
        </AppShell>
    );
}
