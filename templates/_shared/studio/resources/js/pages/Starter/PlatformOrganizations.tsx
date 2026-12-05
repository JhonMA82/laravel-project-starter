import { Head, Link, router, useForm } from '@inertiajs/react';
import { useState, type FormEvent } from 'react';

import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import AppShell from '@/layouts/app-shell';
import { useI18n } from '@/studio/i18n';

interface Organization {
    id: number;
    name: string;
    slug: string;
    suspended: boolean;
    plan_key: string;
    subscription_state: string;
    period_ends_at: string | null;
}

interface Props {
    organizations: Organization[];
    total: number;
    page: number;
    per_page: number;
    q: string | null;
}

function OrganizationSubscription({ organization }: { organization: Organization }) {
    const { t } = useI18n();
    const form = useForm({
        plan_key: organization.plan_key,
        subscription_state: organization.subscription_state,
        suspended: organization.suspended,
        period_ends_at: organization.period_ends_at ?? '',
    });

    function save(event: FormEvent) {
        event.preventDefault();
        form.patch('/platform/organizations/' + organization.id, { preserveScroll: true });
    }

    return (
        <Card>
            <CardHeader>
                <CardTitle className="flex flex-wrap items-center gap-2">
                    {organization.name}
                    {organization.suspended && <Badge variant="destructive">{t('Suspended')}</Badge>}
                </CardTitle>
                <CardDescription>{organization.slug}</CardDescription>
            </CardHeader>
            <CardContent>
                <form onSubmit={save} className="grid gap-3 md:grid-cols-2">
                    <label className="grid gap-2 font-medium">
                        {t('Plan')}
                        <select
                            className="h-8 rounded-lg border bg-background px-2 font-normal"
                            value={form.data.plan_key}
                            onChange={(event) => form.setData('plan_key', event.target.value)}
                        >
                            <option value="starter">{t('Starter')}</option>
                            <option value="growth">{t('Growth')}</option>
                            <option value="enterprise">{t('Enterprise')}</option>
                        </select>
                        {form.errors.plan_key && (
                            <span role="alert" className="text-destructive">
                                {form.errors.plan_key}
                            </span>
                        )}
                    </label>
                    <label className="grid gap-2 font-medium">
                        {t('Subscription state')}
                        <select
                            className="h-8 rounded-lg border bg-background px-2 font-normal"
                            value={form.data.subscription_state}
                            onChange={(event) => form.setData('subscription_state', event.target.value)}
                        >
                            <option value="active">{t('Active')}</option>
                            <option value="trial">{t('Trial')}</option>
                            <option value="paused">{t('Paused')}</option>
                        </select>
                        {form.errors.subscription_state && (
                            <span role="alert" className="text-destructive">
                                {form.errors.subscription_state}
                            </span>
                        )}
                    </label>
                    <label className="grid gap-2 font-medium">
                        {t('End of subscription period')}
                        <Input
                            value={form.data.period_ends_at}
                            placeholder="2027-01-01T00:00:00Z"
                            className="font-normal"
                            onChange={(event) => form.setData('period_ends_at', event.target.value)}
                        />
                        {form.errors.period_ends_at && (
                            <span role="alert" className="text-destructive">
                                {form.errors.period_ends_at}
                            </span>
                        )}
                    </label>
                    <label className="flex items-center gap-2 self-end">
                        <input
                            type="checkbox"
                            checked={form.data.suspended}
                            onChange={(event) => form.setData('suspended', event.target.checked)}
                        />
                        {t('Suspend access')}
                    </label>
                    <div className="flex items-center gap-2">
                        <Button type="submit" disabled={form.processing}>
                            {t('Save subscription')}
                        </Button>
                        {form.recentlySuccessful && <p role="status">{t('Saved.')}</p>}
                    </div>
                </form>
            </CardContent>
        </Card>
    );
}

export default function PlatformOrganizations({ organizations, total, page, per_page, q }: Props) {
    const { t } = useI18n();
    const [search, setSearch] = useState(q ?? '');
    const lastPage = Math.max(1, Math.ceil(total / per_page));

    function submit(event: FormEvent) {
        event.preventDefault();
        router.get('/platform/organizations', { q: search }, { preserveState: true });
    }

    function pageUrl(next: number) {
        const query = new URLSearchParams({ page: String(next), q: q ?? '' });
        return '/platform/organizations?' + query.toString();
    }

    return (
        <AppShell title={t('Platform organizations')}>
            <Head title={t('Platform organizations')} />
            <div className="grid gap-4">
                <form onSubmit={submit} className="flex flex-wrap items-end gap-2">
                    <div className="grid flex-1 gap-1">
                        <Label htmlFor="platform-organization-search">{t('Search organizations')}</Label>
                        <Input
                            id="platform-organization-search"
                            type="search"
                            maxLength={80}
                            value={search}
                            onChange={(event) => setSearch(event.target.value)}
                        />
                    </div>
                    <Button type="submit" variant="outline">
                        {t('Search')}
                    </Button>
                </form>
                {organizations.length === 0 && <p className="text-muted-foreground">{t('No organizations found.')}</p>}
                {organizations.map((organization) => (
                    <OrganizationSubscription key={organization.id} organization={organization} />
                ))}
                <nav aria-label={t('Organizations pagination')} className="flex items-center justify-end gap-2">
                    <span className="text-muted-foreground text-sm">
                        {t('Page {page} of {lastPage}', { page, lastPage })}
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
            </div>
        </AppShell>
    );
}
