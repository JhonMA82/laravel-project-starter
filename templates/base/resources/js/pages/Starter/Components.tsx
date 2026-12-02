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

export default function Components() {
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
                <PageHeader title="Components" description="Interactive reference with sample data." />
                <ChartCard title="Forms and actions">
                    <div className="flex flex-wrap items-end gap-3">
                        <FormField id="sample-name" label="Name">
                            <Input id="sample-name" placeholder="Sample input" />
                        </FormField>
                        <Button onClick={() => setConfirm(true)}>Open confirmation</Button>
                        {confirmed && <StatusBadge tone="success">Confirmed</StatusBadge>}
                    </div>
                    <ConfirmDialog
                        open={confirm}
                        setOpen={setConfirm}
                        onConfirm={() => setConfirmed(true)}
                        title="Confirm example"
                    />
                </ChartCard>
                <ChartCard title="Data display">
                    <div className="space-y-3">
                        <DataTableToolbar>
                            <SearchInput
                                label="Filter sample rows"
                                value={query}
                                onChange={(e) => setQuery(e.target.value)}
                            />
                        </DataTableToolbar>
                        <DataTable
                            rows={filtered}
                            getId={(row) => row.component}
                            columns={[
                                { key: 'name', name: 'Component', render: (row) => row.component },
                                { key: 'variant', name: 'Variant', render: (row) => row.variant },
                            ]}
                        />
                    </div>
                </ChartCard>
                <ChartCard title="States">
                    <div className="grid gap-3 lg:grid-cols-2">
                        <StatsCard label="Sample metric" value={42} />
                        <EmptyState title="No items" description="Items will appear here when added." />
                        <ErrorState title="Sample error" description="The data request did not complete." />
                        <LoadingState label="Sample loading indicator" />
                    </div>
                </ChartCard>
            </PageContainer>
        </AppShell>
    );
}
