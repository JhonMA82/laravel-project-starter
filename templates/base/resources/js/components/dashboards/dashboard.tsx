import { Link } from '@inertiajs/react';
import type { ReactNode } from 'react';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import type { Heading } from '../application/types';
import { EmptyState } from '../feedback/states';
import { useI18n } from '@/studio/i18n';

export function DashboardGrid({ children }: { children: ReactNode }) {
    return <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">{children}</div>;
}

export function StatsCard({ label, value, href }: { label: string; value: number | string; href?: string }) {
    const { formatNumber } = useI18n();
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
                <CardTitle className="text-2xl font-semibold tabular-nums @[260px]/card:text-3xl">
                    {typeof value === 'number' ? formatNumber(value) : value}
                </CardTitle>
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
    const { t, formatDate } = useI18n();
    return items.length ? (
        <ol className="divide-y">
            {items.map((item, index) => (
                <li key={`${item.created_at}-${index}`} className="flex flex-wrap justify-between gap-1 py-2 text-sm">
                    <span>
                        <strong className="font-medium">{item.action}</strong> {item.resource}
                    </span>
                    <time dateTime={item.created_at} className="text-muted-foreground">
                        {formatDate(item.created_at, { dateStyle: 'medium', timeStyle: 'short' })}
                    </time>
                </li>
            ))}
        </ol>
    ) : (
        <EmptyState title={t('No activity yet')} />
    );
}

export const RecentActivity = ActivityTimeline;
