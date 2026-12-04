import { Link, router } from '@inertiajs/react';
import { useState } from 'react';
import {
    ConfirmDialog,
    DataTable,
    DataTableBulkActions,
    DataTableColumnVisibility,
    DataTableExport,
    DataTableFilters,
    DataTablePagination,
    DataTableToolbar,
    PageContainer,
    PageHeader,
    SearchInput,
    StatusBadge,
} from '@/components/enterprise';
import { display, optionLabel, type PageInfo, type Resource, type Row } from '@/components/resources/types';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import AppShell from '@/layouts/app-shell';
import { useI18n } from '@/studio/i18n';

export default function ResourceIndex({
    resource,
    rows,
    filters,
    pagination,
}: {
    resource: Resource;
    rows: Row[];
    filters: Record<string, string>;
    pagination: PageInfo;
}) {
    const { t, formatNumber } = useI18n();
    const [search, setSearch] = useState(filters.q ?? '');
    const [selection, setSelection] = useState<string[]>([]);
    const [hidden, setHidden] = useState<string[]>([]);
    const [confirming, setConfirming] = useState(false);
    const fields = resource.fields.filter((field) => field.filterable);
    const [formFilters, setFormFilters] = useState(filters);
    const update = (changes: Record<string, string | number>) => {
        setSelection([]);
        router.get(resource.path, { ...filters, page: 1, ...changes }, { preserveState: true, preserveScroll: true });
    };
    const firstField = resource.fields[0]?.name;
    const structuredFilters = fields.filter((field) => field.kind === 'enum' || field.kind === 'boolean');
    const textFilters = fields.filter((field) => !structuredFilters.includes(field));
    const columns = resource.fields
        .filter((field) => !hidden.includes(field.name))
        .map((field) => ({
            key: field.name,
            name: t(field.label),
            sortable: field.sortable,
            render: (row: Row) => {
                const text = display(row[field.name]);
                if (field.name === firstField)
                    return (
                        <Link
                            href={`${resource.path}/${row.id}`}
                            className="font-medium underline-offset-4 hover:underline"
                        >
                            {text}
                        </Link>
                    );
                if (field.kind === 'enum' && row[field.name] != null) {
                    return (
                        <StatusBadge tone={text === 'active' ? 'success' : 'neutral'}>
                            {t(optionLabel(text))}
                        </StatusBadge>
                    );
                }
                return (
                    <span className="block max-w-52 truncate" title={text}>
                        {text}
                    </span>
                );
            },
        }));
    const query = new URLSearchParams(Object.entries(filters).filter(([key]) => key !== 'page')).toString();
    return (
        <AppShell title={t(resource.label)}>
            <PageContainer>
                <PageHeader
                    title={t(resource.label)}
                    description={t('{count} records', { count: formatNumber(pagination.total) })}
                    actions={
                        resource.can_create && (
                            <Button asChild>
                                <Link href={`${resource.path}/create`}>{t('Create record')}</Link>
                            </Button>
                        )
                    }
                />
                <DataTableToolbar>
                    <form
                        className="flex flex-wrap gap-2"
                        onSubmit={(event) => {
                            event.preventDefault();
                            const values = Object.fromEntries(
                                textFilters.map((field) => [
                                    `filter_${field.name}`,
                                    formFilters[`filter_${field.name}`] ?? '',
                                ]),
                            );
                            update({ ...values, q: search });
                        }}
                    >
                        <SearchInput
                            label={t('Search {label}', { label: t(resource.label) })}
                            value={search}
                            onChange={(event) => setSearch(event.target.value)}
                        />
                        {textFilters.map((field) => {
                            const key = `filter_${field.name}`;
                            return (
                                <Input
                                    key={key}
                                    aria-label={t('Filter by {label}', { label: t(field.label) })}
                                    placeholder={t(field.label)}
                                    value={formFilters[key] ?? ''}
                                    onChange={(event) => setFormFilters({ ...formFilters, [key]: event.target.value })}
                                />
                            );
                        })}
                        <Button type="submit" variant="outline">
                            {t('Search')}
                        </Button>
                    </form>
                    <DataTableFilters
                        filters={structuredFilters.map((field) => ({
                            key: `filter_${field.name}`,
                            label: t(field.label),
                            options:
                                field.kind === 'boolean'
                                    ? [
                                          { label: t('Yes'), value: 'true' },
                                          { label: t('No'), value: 'false' },
                                      ]
                                    : field.options.map((value) => ({ label: optionLabel(value), value })),
                        }))}
                        values={filters}
                        onChange={(key, value) => update({ [key]: value })}
                    />
                    <DataTableColumnVisibility
                        columns={resource.fields.map((field) => ({ label: t(field.label), value: field.name }))}
                        hidden={hidden}
                        onChange={setHidden}
                    />
                    {resource.can_export && <DataTableExport href={`${resource.path}/export?${query}`} />}
                </DataTableToolbar>
                <DataTableBulkActions count={selection.length}>
                    <Button variant="destructive" onClick={() => setConfirming(true)}>
                        {t('Delete selected')}
                    </Button>
                </DataTableBulkActions>
                <DataTable
                    rows={rows}
                    columns={[
                        ...columns,
                        {
                            key: 'details',
                            name: t('Actions'),
                            sortable: false,
                            render: (row) => (
                                <Button asChild size="sm" variant="ghost">
                                    <Link href={`${resource.path}/${row.id}`}>{t('View')}</Link>
                                </Button>
                            ),
                        },
                    ]}
                    getId={(row) => String(row.id)}
                    sort={
                        filters.sort
                            ? { key: filters.sort, direction: filters.direction === 'desc' ? 'desc' : 'asc' }
                            : undefined
                    }
                    onSort={({ key, direction }) => update({ sort: key, direction })}
                    selection={resource.can_delete ? selection : undefined}
                    onSelectionChange={resource.can_delete ? setSelection : undefined}
                />
                <DataTablePagination
                    page={pagination.page}
                    pageCount={pagination.page_count}
                    onPage={(page) => update({ page })}
                />
                <ConfirmDialog
                    open={confirming}
                    setOpen={setConfirming}
                    title={t('Delete selected records?')}
                    description={t('The selected records will be deleted together.')}
                    onConfirm={() => {
                        router.post(
                            `${resource.path}/bulk-delete`,
                            { ids: selection.map(Number) },
                            {
                                onSuccess: () => setSelection([]),
                                preserveScroll: true,
                            },
                        );
                    }}
                />
            </PageContainer>
        </AppShell>
    );
}
