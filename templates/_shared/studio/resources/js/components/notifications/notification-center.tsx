import type { ReactNode } from 'react';
import { SectionHeader } from '../application/page';
import { useI18n } from '@/studio/i18n';

export function NotificationCenter({ unread, children }: { unread: number; children: ReactNode }) {
    const { t, formatNumber } = useI18n();
    return (
        <section className="space-y-3">
            <SectionHeader
                title={t('Notifications')}
                description={t('{count} unread', { count: formatNumber(unread) })}
            />
            {children}
        </section>
    );
}
