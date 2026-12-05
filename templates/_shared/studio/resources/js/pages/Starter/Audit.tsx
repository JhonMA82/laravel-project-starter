import { Head, Link, router } from '@inertiajs/react';
import { useState, type FormEvent } from 'react';

import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import AppShell from '@/layouts/app-shell';
import { useI18n } from '@/studio/i18n';

interface Entry {
    id: number;
    actor_id: number;
    action: string;
    resource: string;
    resource_id: string;
    correlation_id: string;
    outcome: string;
    changes: string;
    occurred_at: string;
}

interface Filters {
    q: string | null;
    action: string | null;
    resource: string | null;
    actor: number | null;
    outcome: string | null;
}

interface Props {
    entries: Entry[];
    filters: Filters;
    total: number;
    page: number;
    per_page: number;
    can_export: boolean;
}

function params(filters: Filters) {
    return new URLSearchParams(
        Object.entries(filters).flatMap(([key, value]) => (value ? [[key, String(value)]] : [])),
    );
}

export default function Audit({ entries, filters, total, page, per_page, can_export }: Props) {
    const { t, formatDate, formatNumber } = useI18n();
    const [search, setSearch] = useState(filters.q ?? '');
    const [action, setAction] = useState(filters.action ?? '');
    const [resource, setResource] = useState(filters.resource ?? '');
    const [actor, setActor] = useState(filters.actor === null ? '' : String(filters.actor));
    const [outcome, setOutcome] = useState(filters.outcome ?? '');
    const lastPage = Math.max(1, Math.ceil(total / per_page));

    function submit(event: FormEvent) {
        event.preventDefault();
        router.get('/audit', { q: search, action, actor, outcome, resource }, { preserveState: true });
    }

    function pageUrl(target: number) {
        const query = params(filters);
        query.set('page', String(target));
        return '/audit?' + query.toString();
    }

    return (
        <AppShell title="Audit log">
            <Head title={t('Audit log')} />
            <Card>
                <CardHeader>
                    <CardTitle>{t('Activity')}</CardTitle>
                    <CardDescription>{t('{count} matching events', { count: formatNumber(total) })}</CardDescription>
                </CardHeader>
                <CardContent className="grid gap-4">
                    <form onSubmit={submit} className="grid items-end gap-3 sm:grid-cols-2 xl:grid-cols-4">
                        <div className="grid gap-2">
                            <Label htmlFor="audit-search">{t('Search events')}</Label>
                            <Input
                                id="audit-search"
                                type="search"
                                maxLength={100}
                                value={search}
                                onChange={(event) => setSearch(event.target.value)}
                            />
                        </div>
                        <div className="grid gap-2">
                            <Label htmlFor="audit-action">{t('Action')}</Label>
                            <Input
                                id="audit-action"
                                maxLength={64}
                                value={action}
                                placeholder="organization.updated"
                                onChange={(event) => setAction(event.target.value)}
                            />
                        </div>
                        <div className="grid gap-2">
                            <Label htmlFor="audit-resource">{t('Resource')}</Label>
                            <Input
                                id="audit-resource"
                                maxLength={64}
                                value={resource}
                                onChange={(event) => setResource(event.target.value)}
                            />
                        </div>
                        <div className="grid gap-2">
                            <Label htmlFor="audit-actor">{t('Actor ID')}</Label>
                            <Input
                                id="audit-actor"
                                type="number"
                                min={1}
                                value={actor}
                                onChange={(event) => setActor(event.target.value)}
                            />
                        </div>
                        <div className="grid gap-2">
                            <Label htmlFor="audit-result">{t('Result')}</Label>
                            <select
                                id="audit-result"
                                className="h-8 rounded-lg border bg-background px-2"
                                value={outcome}
                                onChange={(event) => setOutcome(event.target.value)}
                            >
                                <option value="">{t('All results')}</option>
                                <option value="applied">{t('Applied')}</option>
                                <option value="denied">{t('Denied')}</option>
                                <option value="failed">{t('Failed')}</option>
                            </select>
                        </div>
                        <div className="flex flex-wrap gap-2 sm:col-span-1 xl:col-span-3 xl:justify-end">
                            <Button type="submit">{t('Apply filters')}</Button>
                            {can_export && (
                                <Button asChild variant="outline">
                                    <a href={'/audit/export?' + params(filters).toString()}>{t('Export CSV')}</a>
                                </Button>
                            )}
                        </div>
                    </form>
                    {entries.length === 0 ? (
                        <p className="rounded-lg border border-dashed px-4 py-8 text-center text-muted-foreground">
                            {t('No events match your filters.')}
                        </p>
                    ) : (
                        <Table>
                            <TableHeader>
                                <TableRow>
                                    <TableHead>{t('Date')}</TableHead>
                                    <TableHead>{t('Actor')}</TableHead>
                                    <TableHead>{t('Action')}</TableHead>
                                    <TableHead>{t('Resource')}</TableHead>
                                    <TableHead>{t('Result')}</TableHead>
                                    <TableHead>{t('Details')}</TableHead>
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                {entries.map((entry) => (
                                    <TableRow key={entry.id}>
                                        <TableCell>
                                            {formatDate(entry.occurred_at, {
                                                dateStyle: 'medium',
                                                timeStyle: 'short',
                                            })}
                                        </TableCell>
                                        <TableCell>#{entry.actor_id}</TableCell>
                                        <TableCell>{entry.action}</TableCell>
                                        <TableCell>
                                            {entry.resource} #{entry.resource_id}
                                        </TableCell>
                                        <TableCell>
                                            <Badge variant="secondary">{entry.outcome}</Badge>
                                        </TableCell>
                                        <TableCell>
                                            <details className="min-w-40">
                                                <summary className="cursor-pointer">{t('View event')}</summary>
                                                <p className="my-2 break-all font-mono text-xs">
                                                    {entry.correlation_id}
                                                </p>
                                                <pre className="max-w-72 whitespace-pre-wrap break-all text-xs">
                                                    {entry.changes}
                                                </pre>
                                            </details>
                                        </TableCell>
                                    </TableRow>
                                ))}
                            </TableBody>
                        </Table>
                    )}
                    <nav aria-label={t('Audit pagination')} className="flex items-center justify-end gap-2">
                        <span className="text-muted-foreground">
                            {t('Page {page} of {count}', {
                                page: formatNumber(page),
                                count: formatNumber(lastPage),
                            })}
                        </span>
                        {page > 1 && (
                            <Button asChild variant="outline">
                                <Link href={pageUrl(page - 1)}>{t('Previous')}</Link>
                            </Button>
                        )}
                        {page < lastPage && (
                            <Button asChild variant="outline">
                                <Link href={pageUrl(page + 1)}>{t('Next')}</Link>
                            </Button>
                        )}
                    </nav>
                </CardContent>
            </Card>
        </AppShell>
    );
}
