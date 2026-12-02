import { Link, router } from '@inertiajs/react';
import { useState } from 'react';
import { ConfirmDialog, PageContainer, PageHeader, ResourceDetail } from '@/components/enterprise';
import { display, type Resource, type Row } from '@/components/resources/types';
import { Button } from '@/components/ui/button';
import AppShell from '@/layouts/app-shell';

export default function ResourceShow({ resource, record }: { resource: Resource; record: Row }) {
    const [confirming, setConfirming] = useState(false);
    const path = `${resource.path}/${record.id}`;
    return (
        <AppShell title={resource.label}>
            <PageContainer>
                <PageHeader
                    title={display(record[resource.fields[0]?.name ?? 'id'])}
                    description={`Record #${record.id}`}
                    actions={
                        <>
                            <Button asChild variant="outline">
                                <Link href={resource.path}>Back to list</Link>
                            </Button>
                            {resource.can_update && (
                                <Button asChild>
                                    <Link href={`${path}/edit`}>Edit</Link>
                                </Button>
                            )}
                            {resource.can_delete && (
                                <Button variant="destructive" onClick={() => setConfirming(true)}>
                                    Delete
                                </Button>
                            )}
                        </>
                    }
                />
                <ResourceDetail
                    values={resource.fields.map((field) => ({
                        label: field.label,
                        value: display(record[field.name]),
                    }))}
                />
                <ConfirmDialog
                    open={confirming}
                    setOpen={setConfirming}
                    title="Delete this record?"
                    onConfirm={() => router.delete(path)}
                />
            </PageContainer>
        </AppShell>
    );
}
