import { router } from '@inertiajs/react';
import { DataTablePagination, FormSection, PageContainer, PageHeader } from '@/components/enterprise';
import { DocumentTable, UploadDocument, type DocumentRecord } from '@/components/resources/documents';
import AppShell from '@/layouts/app-shell';
import { useI18n } from '@/studio/i18n';

export default function Documents({
    documents,
    can_upload,
    can_delete,
}: {
    documents: { items: DocumentRecord[]; page: number; per_page: number; total: number };
    can_upload: boolean;
    can_delete: boolean;
}) {
    const { t } = useI18n();
    return (
        <AppShell title="Documents">
            <PageContainer>
                <PageHeader title={t('Documents')} />
                {can_upload && (
                    <FormSection title={t('Upload a document')} description={t('PDF, PNG, JPEG or WebP up to 8 MB.')}>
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
