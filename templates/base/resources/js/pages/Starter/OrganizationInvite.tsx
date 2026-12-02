import { Head, useForm } from '@inertiajs/react';

import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import AppShell from '@/layouts/app-shell';

export default function OrganizationInvite({ name, accept_url }: { name: string; accept_url: string }) {
    const form = useForm({});
    return (
        <AppShell title="Organization invitation">
            <Head title="Organization invitation" />
            <Card className="max-w-lg">
                <CardHeader>
                    <CardTitle>Join {name}</CardTitle>
                    <CardDescription>Accept the invitation to open this workspace.</CardDescription>
                </CardHeader>
                <CardContent>
                    <Button type="button" disabled={form.processing} onClick={() => form.post(accept_url)}>
                        Accept invitation
                    </Button>
                </CardContent>
            </Card>
        </AppShell>
    );
}
