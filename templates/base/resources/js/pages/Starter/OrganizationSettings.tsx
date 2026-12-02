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

function describeUsage(meter: string, value: number) {
    if (meter === 'document_bytes') {
        return new Intl.NumberFormat(undefined, { maximumFractionDigits: 2 }).format(value / 1024 / 1024) + ' MiB';
    }
    return new Intl.NumberFormat().format(value);
}

export default function OrganizationSettings({
    organization,
    members,
    invitations,
    usage,
    invitation_link,
    invitation_notice,
}: Props) {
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
            breadcrumbs={[{ label: 'Organizations', href: '/organizations' }, { label: organization.name }]}
        >
            <Head title={organization.name + ' settings'} />
            <div className="grid gap-4">
                <div className="grid gap-4 xl:grid-cols-2">
                    <Card>
                        <CardHeader>
                            <CardTitle>Organization settings</CardTitle>
                            <CardDescription>Name, language and time zone for this workspace.</CardDescription>
                        </CardHeader>
                        <CardContent>
                            <form onSubmit={update} className="grid gap-3">
                                <Label htmlFor="settings-name">Organization name</Label>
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
                                <Label htmlFor="settings-timezone">Time zone</Label>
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
                                <Label htmlFor="settings-locale">Language</Label>
                                <select
                                    id="settings-locale"
                                    className="h-8 rounded-lg border bg-background px-2"
                                    value={details.data.locale}
                                    onChange={(event) => details.setData('locale', event.target.value)}
                                >
                                    <option value="en">English</option>
                                    <option value="es-MX">Spanish (Mexico)</option>
                                </select>
                                {details.errors.locale && (
                                    <p role="alert" className="text-destructive">
                                        {details.errors.locale}
                                    </p>
                                )}
                                <Button className="justify-self-start" type="submit" disabled={details.processing}>
                                    Save settings
                                </Button>
                                {details.recentlySuccessful && (
                                    <p role="status" className="text-muted-foreground">
                                        Settings saved.
                                    </p>
                                )}
                            </form>
                        </CardContent>
                    </Card>
                    <Card>
                        <CardHeader>
                            <CardTitle>Plan and usage</CardTitle>
                            <CardDescription className="capitalize">
                                {organization.plan_key} · {organization.subscription_state}
                                {organization.period_ends_at
                                    ? ' · ' + new Date(organization.period_ends_at).toLocaleDateString()
                                    : ''}
                            </CardDescription>
                        </CardHeader>
                        <CardContent className="grid gap-4">
                            {usage.map((entry) => {
                                const label = meterLabels[entry.meter] ?? entry.meter;
                                return (
                                    <div key={entry.meter} className="grid gap-1">
                                        <div className="flex justify-between gap-2">
                                            <span>{label}</span>
                                            <span className="text-muted-foreground">
                                                {describeUsage(entry.meter, entry.used)} /{' '}
                                                {describeUsage(entry.meter, entry.capacity)}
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
                        <CardTitle>Members</CardTitle>
                        <CardDescription>
                            Remove members, transfer ownership, or manage workspace permissions.
                        </CardDescription>
                    </CardHeader>
                    <CardContent className="grid gap-3">
                        <Button asChild variant="outline" className="justify-self-start">
                            <Link href="/settings/roles">Manage roles in active organization</Link>
                        </Button>
                        <ul className="divide-y">
                            {members.map((member) => (
                                <li key={member.id} className="flex flex-wrap items-center justify-between gap-2 py-2">
                                    <div className="min-w-0 break-all">
                                        <p className="font-medium">{member.name}</p>
                                        <p className="text-muted-foreground">{member.email}</p>
                                    </div>
                                    {member.id === organization.owner_id ? (
                                        <Badge variant="secondary">Owner</Badge>
                                    ) : (
                                        <div className="flex flex-wrap gap-2">
                                            <Button
                                                type="button"
                                                variant="outline"
                                                onClick={() =>
                                                    setPending({ kind: 'transfer', id: member.id, label: member.name })
                                                }
                                            >
                                                Transfer ownership
                                            </Button>
                                            <Button
                                                type="button"
                                                variant="destructive"
                                                onClick={() =>
                                                    setPending({ kind: 'remove', id: member.id, label: member.name })
                                                }
                                            >
                                                Remove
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
                        <CardTitle>Invitations</CardTitle>
                    </CardHeader>
                    <CardContent className="grid gap-4">
                        <form onSubmit={invite} className="grid gap-2 sm:grid-cols-[minmax(0,1fr)_auto] sm:items-end">
                            <div className="grid gap-2">
                                <Label htmlFor="invite-email">Invite email</Label>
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
                                Create invitation
                            </Button>
                        </form>
                        {invitation_notice && <p role="status">{invitation_notice}</p>}
                        {invitation_link && (
                            <div className="grid gap-2 rounded-lg bg-muted p-3">
                                <Label htmlFor="invitation-link">Share invitation link</Label>
                                <Input
                                    id="invitation-link"
                                    readOnly
                                    value={invitation_link}
                                    onFocus={(event) => event.target.select()}
                                />
                            </div>
                        )}
                        {invitations.length === 0 ? (
                            <p className="text-muted-foreground">No pending invitations.</p>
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
                                                Expires {new Date(entry.expires_at).toLocaleDateString()}
                                            </p>
                                        </div>
                                        <Button
                                            type="button"
                                            variant="outline"
                                            onClick={() =>
                                                setPending({ kind: 'revoke', id: entry.id, label: entry.email })
                                            }
                                        >
                                            Revoke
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
                                ? 'Transfer ownership'
                                : pending?.kind === 'remove'
                                  ? 'Remove member'
                                  : 'Revoke invitation'}
                        </DialogTitle>
                        <DialogDescription>
                            {pending?.kind === 'transfer'
                                ? 'The new owner takes control of organization settings and membership.'
                                : 'This action revokes workspace access.'}{' '}
                            {pending?.label}
                        </DialogDescription>
                    </DialogHeader>
                    <DialogFooter>
                        <Button type="button" variant="outline" disabled={processing} onClick={() => setPending(null)}>
                            Cancel
                        </Button>
                        <Button type="button" variant="destructive" disabled={processing} onClick={confirm}>
                            Confirm
                        </Button>
                    </DialogFooter>
                </DialogContent>
            </Dialog>
        </AppShell>
    );
}
