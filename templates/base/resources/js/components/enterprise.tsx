import { Link, router } from '@inertiajs/react';
import { AlertCircle, ArrowDown, ArrowDownUp, ArrowUp, Download, Inbox, LoaderCircle, Search } from 'lucide-react';
import type { ChangeEvent, ComponentProps, FormEventHandler, ReactNode } from 'react';
import { useEffect, useId } from 'react';
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import {
    AlertDialog,
    AlertDialogAction,
    AlertDialogCancel,
    AlertDialogContent,
    AlertDialogDescription,
    AlertDialogFooter,
    AlertDialogHeader,
    AlertDialogTitle,
} from '@/components/ui/alert-dialog';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/ui/empty';
import { Input } from '@/components/ui/input';
import { Skeleton } from '@/components/ui/skeleton';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { useStarter } from '@/studio/context';

type Heading = { title: string; description?: string; actions?: ReactNode };

export function PageContainer({ children }: { children: ReactNode }) {
    return <div className="@container/main flex min-w-0 flex-col gap-4 md:gap-6">{children}</div>;
}

export function PageHeader({ title, description, actions }: Heading) {
    return (
        <header className="flex flex-wrap items-end justify-between gap-3">
            <div className="space-y-1">
                <h1 className="text-2xl font-semibold tracking-tight md:text-3xl">{title}</h1>
                {description && <p className="text-sm text-muted-foreground">{description}</p>}
            </div>
            {actions && <ResourceActions>{actions}</ResourceActions>}
        </header>
    );
}

export function SectionHeader({ title, description, actions }: Heading) {
    return (
        <header className="flex flex-wrap items-start justify-between gap-2">
            <div>
                <h2 className="font-semibold tracking-tight">{title}</h2>
                {description && <p className="text-sm text-muted-foreground">{description}</p>}
            </div>
            {actions && <ResourceActions>{actions}</ResourceActions>}
        </header>
    );
}

export function EmptyState({ title, description, actions }: Heading) {
    return (
        <Empty className="border">
            <EmptyHeader>
                <EmptyMedia variant="icon">
                    <Inbox />
                </EmptyMedia>
                <EmptyTitle>{title}</EmptyTitle>
                {description && <EmptyDescription>{description}</EmptyDescription>}
            </EmptyHeader>
            {actions && <EmptyContent>{actions}</EmptyContent>}
        </Empty>
    );
}

export function LoadingState({ label = 'Loading' }: { label?: string }) {
    return (
        <div className="flex items-center gap-2 text-sm text-muted-foreground" role="status">
            <LoaderCircle aria-hidden="true" className="size-4 animate-spin" />
            {label}
        </div>
    );
}

export function ErrorState({ title, description, actions }: Heading) {
    return (
        <Alert variant="destructive" role="alert">
            <AlertCircle />
            <AlertTitle>{title}</AlertTitle>
            {description && <AlertDescription>{description}</AlertDescription>}
            {actions && <div className="mt-2">{actions}</div>}
        </Alert>
    );
}

export function SkeletonPage() {
    return (
        <div className="space-y-4" aria-busy="true" aria-label="Loading page">
            <Skeleton className="h-7 w-48" />
            <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
                {['first', 'second', 'third'].map((key) => (
                    <Skeleton key={key} className="h-28" />
                ))}
            </div>
            <Skeleton className="h-48" />
        </div>
    );
}

export function StatusBadge({
    children,
    tone = 'neutral',
}: {
    children: ReactNode;
    tone?: 'neutral' | 'success' | 'warning' | 'danger';
}) {
    const colors = {
        neutral: 'bg-muted text-muted-foreground',
        success: 'bg-emerald-500/15 text-emerald-800 dark:text-emerald-300',
        warning: 'bg-amber-500/15 text-amber-800 dark:text-amber-300',
        danger: 'bg-destructive/15 text-destructive',
    };
    return (
        <Badge variant="outline" className={colors[tone]}>
            {children}
        </Badge>
    );
}

export function PermissionGate({ permission, children }: { permission: string; children: ReactNode }) {
    const { permissions = [] } = useStarter();
    return permissions.includes(permission) || permissions.includes('*') ? children : null;
}

export function ResourceActions({ children }: { children: ReactNode }) {
    return <div className="flex flex-wrap items-center gap-2">{children}</div>;
}

export function ResourceDetail({ values }: { values: { label: string; value: ReactNode }[] }) {
    return (
        <dl className="grid gap-4 sm:grid-cols-2">
            {values.map(({ label, value }) => (
                <div key={label}>
                    <dt className="text-sm text-muted-foreground">{label}</dt>
                    <dd className="mt-1 break-words text-sm">{value}</dd>
                </div>
            ))}
        </dl>
    );
}

export function SearchInput({ label = 'Search', ...props }: ComponentProps<typeof Input> & { label?: string }) {
    return (
        <label className="relative block">
            <span className="sr-only">{label}</span>
            <Search
                aria-hidden="true"
                className="pointer-events-none absolute start-2 top-2 size-4 text-muted-foreground"
            />
            <Input type="search" className="ps-8" placeholder={label} {...props} />
        </label>
    );
}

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
    if (!rows.length) return <EmptyState title={empty} />;
    const isSelectable = selection !== undefined && onSelectionChange !== undefined;
    return (
        <div className="overflow-hidden rounded-lg border">
            <Table>
                <TableHeader>
                    <TableRow>
                        {isSelectable && (
                            <TableHead scope="col">
                                <span className="sr-only">Selection</span>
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
    const count = Math.max(pageCount, 1);
    return (
        <nav className="flex flex-wrap items-center justify-between gap-2" aria-label="Table pages">
            <p className="text-sm text-muted-foreground">
                Page {page} of {count}
            </p>
            <div className="flex gap-2">
                <Button variant="outline" disabled={page <= 1} onClick={() => onPage(page - 1)}>
                    Previous
                </Button>
                <Button variant="outline" disabled={page >= count} onClick={() => onPage(page + 1)}>
                    Next
                </Button>
            </div>
        </nav>
    );
}

export type SelectOption = { label: string; value: string };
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
                        <option value="">Any</option>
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
    return (
        <details className="rounded border px-2 py-1 text-sm">
            <summary className="cursor-pointer">Columns</summary>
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
    return count > 0 ? (
        <div className="flex items-center gap-2">
            <span role="status" className="text-sm">
                {count} selected
            </span>
            {children}
        </div>
    ) : null;
}

export function DataTableExport({ href }: { href: string }) {
    return (
        <Button asChild variant="outline">
            <a href={href}>
                <Download />
                Export
            </a>
        </Button>
    );
}

export function ResourceForm({
    onSubmit,
    processing,
    children,
    submit = 'Save',
}: {
    onSubmit: FormEventHandler;
    processing: boolean;
    children: ReactNode;
    submit?: string;
}) {
    return (
        <form onSubmit={onSubmit} className="space-y-4" aria-busy={processing}>
            {children}
            <Button type="submit" disabled={processing}>
                {processing && <LoaderCircle className="animate-spin" />}
                {submit}
            </Button>
        </form>
    );
}

export function FormField({
    id,
    label,
    error,
    children,
}: {
    id: string;
    label: string;
    error?: string;
    children: ReactNode;
}) {
    return (
        <div className="grid gap-1.5">
            <label className="text-sm font-medium" htmlFor={id}>
                {label}
            </label>
            {children}
            {error && (
                <p id={`${id}-error`} className="text-sm text-destructive" role="alert">
                    {error}
                </p>
            )}
        </div>
    );
}

export function FormSection({ title, description, children }: Heading & { children: ReactNode }) {
    return (
        <fieldset className="space-y-3 rounded-lg border p-4">
            <legend className="px-1 font-medium">{title}</legend>
            {description && <p className="text-sm text-muted-foreground">{description}</p>}
            {children}
        </fieldset>
    );
}

export function FormErrors({ errors }: { errors: Record<string, string | undefined> }) {
    const messages = Object.entries(errors).filter(([, value]) => value);
    return messages.length ? (
        <Alert variant="destructive" role="alert">
            <AlertCircle />
            <AlertTitle>Correct the highlighted fields</AlertTitle>
            <AlertDescription>
                <ul className="list-inside list-disc">
                    {messages.map(([name, value]) => (
                        <li key={name}>{value}</li>
                    ))}
                </ul>
            </AlertDescription>
        </Alert>
    ) : null;
}

type DateRange = { from: string; to: string };

export function DateRangePicker({ value, onChange }: { value: DateRange; onChange: (range: DateRange) => void }) {
    return (
        <div className="flex flex-wrap gap-2">
            <label className="grid gap-1 text-sm">
                From
                <Input
                    type="date"
                    max={value.to || undefined}
                    value={value.from}
                    onChange={(event) => onChange({ ...value, from: event.target.value })}
                />
            </label>
            <label className="grid gap-1 text-sm">
                To
                <Input
                    type="date"
                    min={value.from || undefined}
                    value={value.to}
                    onChange={(event) => onChange({ ...value, to: event.target.value })}
                />
            </label>
        </div>
    );
}

export const DateRangeFilter = DateRangePicker;

export function Combobox({
    label,
    options,
    value,
    onChange,
}: {
    label: string;
    options: SelectOption[];
    value: string;
    onChange: (value: string) => void;
}) {
    const id = useId();
    return (
        <label className="grid gap-1 text-sm">
            {label}
            <Input list={id} value={value} onChange={(event) => onChange(event.target.value)} />
            <datalist id={id}>
                {options.map((option) => (
                    <option key={option.value} value={option.value}>
                        {option.label}
                    </option>
                ))}
            </datalist>
        </label>
    );
}

export function MultiSelect({
    label,
    options,
    selected,
    onChange,
}: {
    label: string;
    options: SelectOption[];
    selected: string[];
    onChange: (selected: string[]) => void;
}) {
    return (
        <fieldset className="grid gap-1">
            <legend className="mb-1 text-sm font-medium">{label}</legend>
            {options.map((option) => (
                <label key={option.value} className="text-sm">
                    <input
                        type="checkbox"
                        checked={selected.includes(option.value)}
                        onChange={(event) =>
                            onChange(
                                event.target.checked
                                    ? [...selected, option.value]
                                    : selected.filter((value) => value !== option.value),
                            )
                        }
                    />{' '}
                    {option.label}
                </label>
            ))}
        </fieldset>
    );
}

export function FileUploader({
    accept,
    multiple,
    onChange,
}: {
    accept?: string;
    multiple?: boolean;
    onChange: (files: File[]) => void;
}) {
    function select(event: ChangeEvent<HTMLInputElement>) {
        onChange(Array.from(event.target.files ?? []));
    }
    return (
        <label className="grid gap-1 text-sm">
            Choose {multiple ? 'files' : 'file'}
            <Input type="file" accept={accept} multiple={multiple} onChange={select} />
        </label>
    );
}

export function UnsavedChangesGuard({ dirty }: { dirty: boolean }) {
    useEffect(() => {
        if (!dirty) return;
        const unload = (event: BeforeUnloadEvent) => event.preventDefault();
        window.addEventListener('beforeunload', unload);
        const off = router.on('before', ({ detail }) => {
            if (detail.visit.method === 'get') return window.confirm('Leave without saving changes?');
        });
        return () => {
            off();
            window.removeEventListener('beforeunload', unload);
        };
    }, [dirty]);
    return null;
}

export function ConfirmDialog({
    open,
    setOpen,
    title,
    description,
    onConfirm,
}: Heading & { open: boolean; setOpen: (open: boolean) => void; onConfirm: () => void }) {
    return (
        <AlertDialog open={open} onOpenChange={setOpen}>
            <AlertDialogContent>
                <AlertDialogHeader>
                    <AlertDialogTitle>{title}</AlertDialogTitle>
                    <AlertDialogDescription>{description ?? 'Confirm this action to continue.'}</AlertDialogDescription>
                </AlertDialogHeader>
                <AlertDialogFooter>
                    <AlertDialogCancel>Cancel</AlertDialogCancel>
                    <AlertDialogAction onClick={onConfirm}>Confirm</AlertDialogAction>
                </AlertDialogFooter>
            </AlertDialogContent>
        </AlertDialog>
    );
}

export function DashboardGrid({ children }: { children: ReactNode }) {
    return <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">{children}</div>;
}

export function StatsCard({ label, value, href }: { label: string; value: number | string; href?: string }) {
    return (
        <Card className="@container/card shadow-xs">
            <CardHeader>
                <CardDescription>
                    {href ? (
                        <Link href={href} className="hover:underline">
                            {label}
                        </Link>
                    ) : (
                        label
                    )}
                </CardDescription>
                <CardTitle className="text-2xl font-semibold tabular-nums @[260px]/card:text-3xl">{value}</CardTitle>
            </CardHeader>
        </Card>
    );
}

export const MetricCard = StatsCard;
export const KpiWidget = StatsCard;

export function ChartCard({ title, description, children }: Heading & { children: ReactNode }) {
    return (
        <Card>
            <CardHeader>
                <CardTitle>{title}</CardTitle>
                {description && <CardDescription>{description}</CardDescription>}
            </CardHeader>
            <CardContent>{children}</CardContent>
        </Card>
    );
}

export type Activity = { action: string; resource: string; created_at: string };

export function ActivityTimeline({ items }: { items: Activity[] }) {
    return items.length ? (
        <ol className="divide-y">
            {items.map((item, index) => (
                <li key={`${item.created_at}-${index}`} className="flex flex-wrap justify-between gap-1 py-2 text-sm">
                    <span>
                        <strong className="font-medium">{item.action}</strong> {item.resource}
                    </span>
                    <time dateTime={item.created_at} className="text-muted-foreground">
                        {item.created_at}
                    </time>
                </li>
            ))}
        </ol>
    ) : (
        <EmptyState title="No activity yet" />
    );
}

export const RecentActivity = ActivityTimeline;

export function NotificationCenter({ unread, children }: { unread: number; children: ReactNode }) {
    return (
        <section className="space-y-3">
            <SectionHeader title="Notifications" description={`${unread} unread`} />
            {children}
        </section>
    );
}
