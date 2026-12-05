import { useState } from 'react';
import {
    ChartCard,
    ConfirmDialog,
    DataTable,
    DataTableToolbar,
    EmptyState,
    ErrorState,
    FormField,
    LoadingState,
    PageContainer,
    PageHeader,
    SearchInput,
    StatsCard,
    StatusBadge,
} from '@/components/enterprise';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import AppShell from '@/layouts/app-shell';
import { useI18n } from '@/studio/i18n';

export default function Components() {
    const { t } = useI18n();
    const [confirm, setConfirm] = useState(false);
    const [query, setQuery] = useState('');
    const [confirmed, setConfirmed] = useState(false);
    const rows = [
        { component: 'Button', variant: 'Primary' },
        { component: 'StatusBadge', variant: 'Success' },
        { component: 'Input', variant: 'Default' },
    ];
    const filtered = rows.filter((row) => row.component.toLowerCase().includes(query.trim().toLowerCase()));

    return (
        <AppShell title="Components">
            <PageContainer>
                <PageHeader title={t('Components')} description={t('Interactive reference with sample data.')} />
                <ChartCard title={t('Forms and actions')}>
                    <div className="flex flex-wrap items-end gap-3">
                        <FormField id="sample-name" label={t('Name')}>
                            <Input id="sample-name" placeholder={t('Sample input')} />
                        </FormField>
                        <Button onClick={() => setConfirm(true)}>{t('Open confirmation')}</Button>
                        {confirmed && <StatusBadge tone="success">{t('Confirmed')}</StatusBadge>}
                    </div>
                    <ConfirmDialog
                        open={confirm}
                        setOpen={setConfirm}
                        onConfirm={() => setConfirmed(true)}
                        title={t('Confirm example')}
                    />
                </ChartCard>
                <ChartCard title={t('Data display')}>
                    <div className="space-y-3">
                        <DataTableToolbar>
                            <SearchInput
                                label={t('Filter sample rows')}
                                value={query}
                                onChange={(e) => setQuery(e.target.value)}
                            />
                        </DataTableToolbar>
                        <DataTable
                            rows={filtered}
                            getId={(row) => row.component}
                            columns={[
                                { key: 'name', name: t('Component'), render: (row) => row.component },
                                { key: 'variant', name: t('Variant'), render: (row) => row.variant },
                            ]}
                        />
                    </div>
                </ChartCard>
                <ChartCard title={t('States')}>
                    <div className="grid gap-3 lg:grid-cols-2">
                        <StatsCard label={t('Sample metric')} value={42} />
                        <EmptyState title={t('No items')} description={t('Items will appear here when added.')} />
                        <ErrorState title={t('Sample error')} description={t('The data request did not complete.')} />
                        <LoadingState label={t('Sample loading indicator')} />
                    </div>
                </ChartCard>
            </PageContainer>
        </AppShell>
    );
}
