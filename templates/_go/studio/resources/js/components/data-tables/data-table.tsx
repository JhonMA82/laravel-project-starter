import { ArrowDown, ArrowDownUp, ArrowUp, Download } from 'lucide-react';
import type { ReactNode } from 'react';
import { Button } from '@/components/ui/button';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import type { SelectOption } from '../application/types';
import { EmptyState } from '../feedback/states';
import { useI18n } from '@/studio/i18n';

export type TableColumn<Row> = { key: string; name: string; render: (row: Row) => ReactNode; sortable?: boolean };
export type TableSort = { key: string; direction: 'asc' | 'desc' };

export function DataTable<Row>({
    rows,
    columns,
    getId,
    sort,
    onSort,
    selection,
    onSelectionChange,
    empty = 'No results',
}: {
    rows: Row[];
    columns: TableColumn<Row>[];
    getId: (row: Row) => string;
    sort?: TableSort;
    onSort?: (sort: TableSort) => void;
    selection?: string[];
    onSelectionChange?: (selection: string[]) => void;
    empty?: string;
}) {
    const { t } = useI18n();
    if (!rows.length) return <EmptyState title={t(empty)} />;
    const isSelectable = selection !== undefined && onSelectionChange !== undefined;
    return (
        <div className="overflow-hidden rounded-lg border">
            <Table>
                <TableHeader>
                    <TableRow>
                        {isSelectable && (
                            <TableHead scope="col">
                                <span className="sr-only">{t('Selection')}</span>
                            </TableHead>
                        )}
                        {columns.map((column) => {
                            const direction = sort?.key === column.key ? sort.direction : undefined;
                            return (
                                <TableHead
                                    key={column.key}
                                    scope="col"
                                    aria-sort={
                                        direction === 'asc'
                                            ? 'ascending'
                                            : direction === 'desc'
                                              ? 'descending'
                                              : undefined
                                    }
                                >
                                    {column.sortable && onSort ? (
                                        <Button
                                            variant="ghost"
                                            size="xs"
                                            onClick={() =>
                                                onSort({
                                                    key: column.key,
                                                    direction: direction === 'asc' ? 'desc' : 'asc',
                                                })
                                            }
                                        >
                                            {column.name}
                                            {direction === 'asc' ? (
                                                <ArrowUp />
                                            ) : direction === 'desc' ? (
                                                <ArrowDown />
                                            ) : (
                                                <ArrowDownUp />
                                            )}
                                        </Button>
                                    ) : (
                                        column.name
                                    )}
                                </TableHead>
                            );
                        })}
                    </TableRow>
                </TableHeader>
                <TableBody>
                    {rows.map((row) => {
                        const id = getId(row);
                        return (
                            <TableRow key={id}>
                                {isSelectable && (
                                    <TableCell>
                                        <input
                                            type="checkbox"
                                            aria-label={`Select row ${id}`}
                                            checked={selection.includes(id)}
                                            onChange={(event) =>
                                                onSelectionChange(
                                                    event.target.checked
                                                        ? [...selection, id]
                                                        : selection.filter((item) => item !== id),
                                                )
                                            }
                                        />
                                    </TableCell>
                                )}
                                {columns.map((column) => (
                                    <TableCell key={column.key}>{column.render(row)}</TableCell>
                                ))}
                            </TableRow>
                        );
                    })}
                </TableBody>
            </Table>
        </div>
    );
}

export function DataTableToolbar({ children }: { children: ReactNode }) {
    return (
        <div className="flex flex-wrap items-center gap-2" aria-label="Table controls">
            {children}
        </div>
    );
}

export function DataTablePagination({
    page,
    pageCount,
    onPage,
}: {
    page: number;
    pageCount: number;
    onPage: (page: number) => void;
}) {
    const { t, formatNumber } = useI18n();
    const count = Math.max(pageCount, 1);
    return (
        <nav
            className="flex flex-wrap items-center justify-between gap-2"
            aria-label={t('Page {page} of {count}', { page: page, count })}
        >
            <p className="text-sm text-muted-foreground">
                {t('Page {page} of {count}', { page: formatNumber(page), count: formatNumber(count) })}
            </p>
            <div className="flex gap-2">
                <Button variant="outline" disabled={page <= 1} onClick={() => onPage(page - 1)}>
                    {t('Previous')}
                </Button>
                <Button variant="outline" disabled={page >= count} onClick={() => onPage(page + 1)}>
                    {t('Next')}
                </Button>
            </div>
        </nav>
    );
}

type Filter = { key: string; label: string; options: SelectOption[] };

export function DataTableFilters({
    filters,
    values,
    onChange,
}: {
    filters: Filter[];
    values: Record<string, string>;
    onChange: (key: string, value: string) => void;
}) {
    const { t } = useI18n();
    return (
        <div className="flex flex-wrap items-center gap-2">
            {filters.map((filter) => (
                <label className="text-sm" key={filter.key}>
                    {filter.label}{' '}
                    <select
                        className="rounded-md border bg-background px-2 py-1"
                        value={values[filter.key] ?? ''}
                        onChange={(event) => onChange(filter.key, event.target.value)}
                    >
                        <option value="">{t('Any')}</option>
                        {filter.options.map((option) => (
                            <option key={option.value} value={option.value}>
                                {option.label}
                            </option>
                        ))}
                    </select>
                </label>
            ))}
        </div>
    );
}

export const FilterBuilder = DataTableFilters;

export function DataTableColumnVisibility({
    columns,
    hidden,
    onChange,
}: {
    columns: SelectOption[];
    hidden: string[];
    onChange: (hidden: string[]) => void;
}) {
    const { t } = useI18n();
    return (
        <details className="rounded border px-2 py-1 text-sm">
            <summary className="cursor-pointer">{t('Columns')}</summary>
            <div className="grid gap-1 py-2">
                {columns.map(({ label, value }) => (
                    <label key={value}>
                        <input
                            type="checkbox"
                            checked={!hidden.includes(value)}
                            onChange={(event) =>
                                onChange(
                                    event.target.checked ? hidden.filter((id) => id !== value) : [...hidden, value],
                                )
                            }
                        />{' '}
                        {label}
                    </label>
                ))}
            </div>
        </details>
    );
}

export function DataTableBulkActions({ count, children }: { count: number; children: ReactNode }) {
    const { t, formatNumber } = useI18n();
    return count > 0 ? (
        <div className="flex items-center gap-2">
            <span role="status" className="text-sm">
                {t('{count} selected', { count: formatNumber(count) })}
            </span>
            {children}
        </div>
    ) : null;
}

export function DataTableExport({ href }: { href: string }) {
    const { t } = useI18n();
    return (
        <Button asChild variant="outline">
            <a href={href}>
                <Download />
                {t('Export')}
            </a>
        </Button>
    );
}
