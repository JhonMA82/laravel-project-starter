import { router } from '@inertiajs/react';
import { DataTablePagination, FormSection, PageContainer, PageHeader } from '@/components/enterprise';
import { DocumentTable, UploadDocument, type DocumentRecord } from '@/components/resources/documents';
import AppShell from '@/layouts/app-shell';

export default function Documents({
    documents,
    can_upload,
    can_delete,
}: {
    documents: { items: DocumentRecord[]; page: number; per_page: number; total: number };
    can_upload: boolean;
    can_delete: boolean;
}) {
    return (
        <AppShell title="Documents">
            <PageContainer>
                <PageHeader title="Documents" />
                {can_upload && (
                    <FormSection title="Upload a document" description="PDF, PNG, JPEG or WebP up to 8 MB.">
                        <UploadDocument path="/documents" />
                    </FormSection>
                )}
                <DocumentTable rows={documents.items} path="/documents" editable={can_delete} />
                <DataTablePagination
                    page={documents.page}
                    pageCount={Math.ceil(documents.total / documents.per_page)}
                    onPage={(page) => router.get('/documents', { page }, { preserveScroll: true })}
                />
            </PageContainer>
        </AppShell>
    );
}
