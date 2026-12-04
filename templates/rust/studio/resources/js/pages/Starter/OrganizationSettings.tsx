import { Head, Link, router, useForm } from '@inertiajs/react';
import { useState, type FormEvent } from 'react';

import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import {
    Dialog,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
} from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Progress } from '@/components/ui/progress';
import AppShell from '@/layouts/app-shell';
import { useI18n } from '@/studio/i18n';

interface Props {
    organization: {
        id: number;
        owner_id: number;
        name: string;
        timezone: string;
        locale: string;
        plan_key: string;
        subscription_state: string;
        period_ends_at: string | null;
    };
    members: { id: number; name: string; email: string }[];
    invitations: { id: number; email: string; expires_at: string }[];
    usage: { meter: string; used: number; capacity: number }[];
    invitation_link: string | null;
    invitation_notice: string | null;
}

type PendingAction = { kind: 'remove' | 'revoke' | 'transfer'; id: number; label: string };

const meterLabels: Record<string, string> = {
    members: 'Members',
    customers: 'Customers',
    documents: 'Documents',
    document_bytes: 'Document storage',
};

function describeUsage(
    meter: string,
    value: number,
    formatNumber: (value: number, options?: Intl.NumberFormatOptions) => string,
) {
    if (meter === 'document_bytes') {
        return formatNumber(value / 1024 / 1024, { maximumFractionDigits: 2 }) + ' MiB';
    }
    return formatNumber(value);
}

export default function OrganizationSettings({
    organization,
    members,
    invitations,
    usage,
    invitation_link,
    invitation_notice,
}: Props) {
    const { t, formatDate, formatNumber } = useI18n();
    const details = useForm({ name: organization.name, timezone: organization.timezone, locale: organization.locale });
    const invitation = useForm({ email: '' });
    const [pending, setPending] = useState<PendingAction | null>(null);
    const [processing, setProcessing] = useState(false);
    const prefix = '/organizations/' + organization.id;

    function update(event: FormEvent) {
        event.preventDefault();
        details.patch(prefix + '/settings', { preserveScroll: true });
    }

    function invite(event: FormEvent) {
        event.preventDefault();
        invitation.post(prefix + '/invitations', {
            preserveScroll: true,
            onSuccess: () => invitation.reset(),
        });
    }

    function confirm() {
        if (!pending) return;
        setProcessing(true);
        const options = {
            preserveScroll: true,
            onFinish: () => {
                setProcessing(false);
                setPending(null);
            },
        };
        if (pending.kind === 'transfer') {
            router.post(prefix + '/ownership', { user_id: pending.id }, options);
        } else {
            const child = pending.kind === 'remove' ? '/members/' : '/invitations/';
            router.delete(prefix + child + pending.id, options);
        }
    }

    return (
        <AppShell
            title={organization.name}
            breadcrumbs={[{ label: t('Organizations'), href: '/organizations' }, { label: organization.name }]}
        >
            <Head title={t('{name} settings', { name: organization.name })} />
            <div className="grid gap-4">
                <div className="grid gap-4 xl:grid-cols-2">
                    <Card>
                        <CardHeader>
                            <CardTitle>{t('Organization settings')}</CardTitle>
                            <CardDescription>{t('Name, language and time zone for this workspace.')}</CardDescription>
                        </CardHeader>
                        <CardContent>
                            <form onSubmit={update} className="grid gap-3">
                                <Label htmlFor="settings-name">{t('Organization name')}</Label>
                                <Input
                                    id="settings-name"
                                    value={details.data.name}
                                    maxLength={100}
                                    required
                                    onChange={(event) => details.setData('name', event.target.value)}
                                />
                                {details.errors.name && (
                                    <p role="alert" className="text-destructive">
                                        {details.errors.name}
                                    </p>
                                )}
                                <Label htmlFor="settings-timezone">{t('Time zone')}</Label>
                                <Input
                                    id="settings-timezone"
                                    value={details.data.timezone}
                                    required
                                    maxLength={64}
                                    placeholder="America/Monterrey"
                                    onChange={(event) => details.setData('timezone', event.target.value)}
                                />
                                {details.errors.timezone && (
                                    <p role="alert" className="text-destructive">
                                        {details.errors.timezone}
                                    </p>
                                )}
                                <Label htmlFor="settings-locale">{t('Language')}</Label>
                                <select
                                    id="settings-locale"
                                    className="h-8 rounded-lg border bg-background px-2"
                                    value={details.data.locale}
                                    onChange={(event) => details.setData('locale', event.target.value)}
                                >
                                    <option value="en">{t('English')}</option>
                                    <option value="es-MX">{t('Spanish (Mexico)')}</option>
                                </select>
                                {details.errors.locale && (
                                    <p role="alert" className="text-destructive">
                                        {details.errors.locale}
                                    </p>
                                )}
                                <Button className="justify-self-start" type="submit" disabled={details.processing}>
                                    {t('Save settings')}
                                </Button>
                                {details.recentlySuccessful && (
                                    <p role="status" className="text-muted-foreground">
                                        {t('Settings saved.')}
                                    </p>
                                )}
                            </form>
                        </CardContent>
                    </Card>
                    <Card>
                        <CardHeader>
                            <CardTitle>{t('Plan and usage')}</CardTitle>
                            <CardDescription className="capitalize">
                                {organization.plan_key} · {organization.subscription_state}
                                {organization.period_ends_at ? ' · ' + formatDate(organization.period_ends_at) : ''}
                            </CardDescription>
                        </CardHeader>
                        <CardContent className="grid gap-4">
                            {usage.map((entry) => {
                                const label = t(meterLabels[entry.meter] ?? entry.meter);
                                return (
                                    <div key={entry.meter} className="grid gap-1">
                                        <div className="flex justify-between gap-2">
                                            <span>{label}</span>
                                            <span className="text-muted-foreground">
                                                {describeUsage(entry.meter, entry.used, formatNumber)} /{' '}
                                                {describeUsage(entry.meter, entry.capacity, formatNumber)}
                                            </span>
                                        </div>
                                        <Progress
                                            aria-label={label}
                                            value={Math.min(
                                                100,
                                                entry.capacity ? (100 * entry.used) / entry.capacity : 100,
                                            )}
                                        />
                                    </div>
                                );
                            })}
                        </CardContent>
                    </Card>
                </div>
                <Card>
                    <CardHeader>
                        <CardTitle>{t('Members')}</CardTitle>
                        <CardDescription>
                            {t('Remove members, transfer ownership, or manage workspace permissions.')}
                        </CardDescription>
                    </CardHeader>
                    <CardContent className="grid gap-3">
                        <Button asChild variant="outline" className="justify-self-start">
                            <Link href="/settings/roles">{t('Manage roles in active organization')}</Link>
                        </Button>
                        <ul className="divide-y">
                            {members.map((member) => (
                                <li key={member.id} className="flex flex-wrap items-center justify-between gap-2 py-2">
                                    <div className="min-w-0 break-all">
                                        <p className="font-medium">{member.name}</p>
                                        <p className="text-muted-foreground">{member.email}</p>
                                    </div>
                                    {member.id === organization.owner_id ? (
                                        <Badge variant="secondary">{t('Owner')}</Badge>
                                    ) : (
                                        <div className="flex flex-wrap gap-2">
                                            <Button
                                                type="button"
                                                variant="outline"
                                                onClick={() =>
                                                    setPending({ kind: 'transfer', id: member.id, label: member.name })
                                                }
                                            >
                                                {t('Transfer ownership')}
                                            </Button>
                                            <Button
                                                type="button"
                                                variant="destructive"
                                                onClick={() =>
                                                    setPending({ kind: 'remove', id: member.id, label: member.name })
                                                }
                                            >
                                                {t('Remove')}
                                            </Button>
                                        </div>
                                    )}
                                </li>
                            ))}
                        </ul>
                    </CardContent>
                </Card>
                <Card>
                    <CardHeader>
                        <CardTitle>{t('Invitations')}</CardTitle>
                    </CardHeader>
                    <CardContent className="grid gap-4">
                        <form onSubmit={invite} className="grid gap-2 sm:grid-cols-[minmax(0,1fr)_auto] sm:items-end">
                            <div className="grid gap-2">
                                <Label htmlFor="invite-email">{t('Invite email')}</Label>
                                <Input
                                    id="invite-email"
                                    type="email"
                                    autoComplete="email"
                                    required
                                    maxLength={254}
                                    value={invitation.data.email}
                                    onChange={(event) => invitation.setData('email', event.target.value)}
                                />
                                {invitation.errors.email && (
                                    <p role="alert" className="text-destructive">
                                        {invitation.errors.email}
                                    </p>
                                )}
                            </div>
                            <Button type="submit" disabled={invitation.processing}>
                                {t('Create invitation')}
                            </Button>
                        </form>
                        {invitation_notice && <p role="status">{invitation_notice}</p>}
                        {invitation_link && (
                            <div className="grid gap-2 rounded-lg bg-muted p-3">
                                <Label htmlFor="invitation-link">{t('Share invitation link')}</Label>
                                <Input
                                    id="invitation-link"
                                    readOnly
                                    value={invitation_link}
                                    onFocus={(event) => event.target.select()}
                                />
                            </div>
                        )}
                        {invitations.length === 0 ? (
                            <p className="text-muted-foreground">{t('No pending invitations.')}</p>
                        ) : (
                            <ul className="divide-y">
                                {invitations.map((entry) => (
                                    <li
                                        key={entry.id}
                                        className="flex flex-wrap items-center justify-between gap-2 py-2"
                                    >
                                        <div className="min-w-0 break-all">
                                            <p>{entry.email}</p>
                                            <p className="text-muted-foreground">
                                                {t('Expires {date}', { date: formatDate(entry.expires_at) })}
                                            </p>
                                        </div>
                                        <Button
                                            type="button"
                                            variant="outline"
                                            onClick={() =>
                                                setPending({ kind: 'revoke', id: entry.id, label: entry.email })
                                            }
                                        >
                                            {t('Revoke')}
                                        </Button>
                                    </li>
                                ))}
                            </ul>
                        )}
                    </CardContent>
                </Card>
            </div>
            <Dialog
                open={pending !== null}
                onOpenChange={(open) => {
                    if (!open && !processing) setPending(null);
                }}
            >
                <DialogContent>
                    <DialogHeader>
                        <DialogTitle>
                            {pending?.kind === 'transfer'
                                ? t('Transfer ownership')
                                : pending?.kind === 'remove'
                                  ? t('Remove member')
                                  : t('Revoke invitation')}
                        </DialogTitle>
                        <DialogDescription>
                            {pending?.kind === 'transfer'
                                ? t('The new owner takes control of organization settings and membership.')
                                : t('This action revokes workspace access.')}{' '}
                            {pending?.label}
                        </DialogDescription>
                    </DialogHeader>
                    <DialogFooter>
                        <Button type="button" variant="outline" disabled={processing} onClick={() => setPending(null)}>
                            {t('Cancel')}
                        </Button>
                        <Button type="button" variant="destructive" disabled={processing} onClick={confirm}>
                            {t('Confirm')}
                        </Button>
                    </DialogFooter>
                </DialogContent>
            </Dialog>
        </AppShell>
    );
}
