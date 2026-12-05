import { Head, Link, router, useForm } from '@inertiajs/react';
import type { FormEvent } from 'react';

import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import AppShell from '@/layouts/app-shell';
import { useI18n } from '@/studio/i18n';

interface Organization {
    id: number;
    owner_id: number;
    name: string;
    slug: string;
    plan_key: string;
    suspended: boolean;
}

interface Props {
    organizations: Organization[];
    active_id: number | null;
    user_id: number;
    can_create: boolean;
}

export default function Organizations({ organizations, active_id, user_id, can_create }: Props) {
    const form = useForm({ name: '' });
    const { t } = useI18n();

    const submit = (event: FormEvent) => {
        event.preventDefault();
        form.post('/organizations');
    };

    return (
        <AppShell title={t('Organizations')}>
            <Head title={t('Organizations')} />
            <div className="grid items-start gap-4 lg:grid-cols-[minmax(0,2fr)_minmax(0,1fr)]">
                <Card>
                    <CardHeader>
                        <CardTitle>{t('Your organizations')}</CardTitle>
                        <CardDescription>{t('Choose a workspace to access its records and settings.')}</CardDescription>
                    </CardHeader>
                    <CardContent>
                        {organizations.length === 0 ? (
                            <p className="text-sm text-muted-foreground">{t('You have no memberships yet.')}</p>
                        ) : (
                            <ul className="divide-y">
                                {organizations.map((org) => (
                                    <li key={org.id} className="flex flex-wrap items-center justify-between gap-3 py-3">
                                        <div className="min-w-0">
                                            <div className="flex items-center gap-2">
                                                <p className="font-medium">{org.name}</p>
                                                {org.suspended && <Badge variant="destructive">{t('Suspended')}</Badge>}
                                                {org.id === active_id && (
                                                    <Badge variant="secondary">{t('Active')}</Badge>
                                                )}
                                            </div>
                                            <p className="text-muted-foreground capitalize">{org.plan_key}</p>
                                        </div>
                                        <div className="flex flex-wrap gap-2">
                                            {org.owner_id === user_id && !org.suspended && (
                                                <Button variant="outline" asChild>
                                                    <Link href={'/organizations/' + org.id + '/settings'}>
                                                        {t('Settings')}
                                                    </Link>
                                                </Button>
                                            )}
                                            {org.id !== active_id && !org.suspended && (
                                                <Button
                                                    type="button"
                                                    onClick={() =>
                                                        router.post('/organizations/switch', {
                                                            organization_id: org.id,
                                                        })
                                                    }
                                                >
                                                    {t('Switch to {name}', { name: org.name })}
                                                </Button>
                                            )}
                                        </div>
                                    </li>
                                ))}
                            </ul>
                        )}
                    </CardContent>
                </Card>
                <Card>
                    <CardHeader>
                        <CardTitle>{t('Create an organization')}</CardTitle>
                    </CardHeader>
                    <CardContent>
                        {can_create ? (
                            <form onSubmit={submit} className="grid gap-3">
                                <Label htmlFor="organization-name">{t('Organization name')}</Label>
                                <Input
                                    id="organization-name"
                                    required
                                    maxLength={100}
                                    value={form.data.name}
                                    onChange={(event) => form.setData('name', event.target.value)}
                                    aria-invalid={Boolean(form.errors.name)}
                                />
                                {form.errors.name && (
                                    <p role="alert" className="text-destructive">
                                        {form.errors.name}
                                    </p>
                                )}
                                <Button type="submit" disabled={form.processing}>
                                    {t('Create organization')}
                                </Button>
                            </form>
                        ) : (
                            <p className="text-muted-foreground">
                                {t('Verify your email before creating an organization.')}
                            </p>
                        )}
                    </CardContent>
                </Card>
            </div>
        </AppShell>
    );
}
