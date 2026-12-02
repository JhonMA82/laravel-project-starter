import { router, useForm } from '@inertiajs/react';
import Echo from 'laravel-echo';
import Pusher from 'pusher-js';
import { useEffect } from 'react';
import { EmptyState, FormSection, PageContainer, PageHeader, ResourceForm } from '@/components/enterprise';
import { Button } from '@/components/ui/button';
import AppShell from '@/layouts/app-shell';
import { useI18n } from '@/studio/i18n';

type Notice = { id: string; title: string; body: string; read_at: string | null; created_at: string };

export default function Notifications({
    notifications,
    email_enabled,
    notification_channel,
}: {
    notifications: Notice[];
    email_enabled: boolean;
    notification_channel: string;
}) {
    const { t, formatDate } = useI18n();
    const form = useForm({ email_enabled });
    useEffect(() => {
        const key = import.meta.env.VITE_REVERB_APP_KEY;
        if (!key) return;
        const echo = new Echo({
            broadcaster: 'reverb',
            Pusher,
            key,
            wsHost: import.meta.env.VITE_REVERB_HOST ?? window.location.hostname,
            wsPort: Number(import.meta.env.VITE_REVERB_PORT ?? 80),
            wssPort: Number(import.meta.env.VITE_REVERB_PORT ?? 443),
            forceTLS: import.meta.env.VITE_REVERB_SCHEME === 'https',
            enabledTransports: ['ws', 'wss'],
            authEndpoint: '/broadcasting/auth',
        });
        echo.private(notification_channel).listen('.notifications.updated', () =>
            router.reload({ only: ['notifications', '_starter'] }),
        );
        return () => {
            echo.leave(notification_channel);
            echo.disconnect();
        };
    }, [notification_channel]);
    return (
        <AppShell title="Notifications">
            <PageContainer>
                <PageHeader
                    title={t('Notifications')}
                    actions={
                        notifications.some((notice) => !notice.read_at) && (
                            <Button variant="outline" onClick={() => router.post('/notifications/read-all')}>
                                {t('Mark all as read')}
                            </Button>
                        )
                    }
                />
                {notifications.length === 0 ? (
                    <EmptyState title={t('No notifications')} />
                ) : (
                    <ul className="divide-y rounded-lg border">
                        {notifications.map((notice) => (
                            <li key={notice.id} className="flex flex-wrap items-start justify-between gap-4 p-4">
                                <div>
                                    <h2 className={notice.read_at ? 'font-medium' : 'font-semibold'}>{notice.title}</h2>
                                    <p className="text-sm text-muted-foreground">{notice.body}</p>
                                    <time className="text-xs text-muted-foreground" dateTime={notice.created_at}>
                                        {formatDate(notice.created_at, {
                                            dateStyle: 'medium',
                                            timeStyle: 'short',
                                        })}
                                    </time>
                                </div>
                                {!notice.read_at && (
                                    <Button
                                        size="sm"
                                        variant="outline"
                                        onClick={() => router.post(`/notifications/${notice.id}/read`)}
                                    >
                                        {t('Mark as read')}
                                    </Button>
                                )}
                            </li>
                        ))}
                    </ul>
                )}
                <FormSection title={t('Preferences')}>
                    <ResourceForm
                        processing={form.processing}
                        onSubmit={(event) => {
                            event.preventDefault();
                            form.put('/notifications/preferences');
                        }}
                    >
                        <label className="flex items-center gap-2 text-sm">
                            <input
                                type="checkbox"
                                checked={form.data.email_enabled}
                                onChange={(event) => form.setData('email_enabled', event.target.checked)}
                            />{' '}
                            {t('Send copies by email')}
                        </label>
                    </ResourceForm>
                </FormSection>
            </PageContainer>
        </AppShell>
    );
}
