import {
    ActivityTimeline,
    ChartCard,
    DashboardGrid,
    EmptyState,
    PageContainer,
    PageHeader,
    StatsCard,
    type Activity,
} from '@/components/enterprise';
import AppShell from '@/layouts/app-shell';
import { useI18n } from '@/studio/i18n';

type Metric = { label: string; value: number; href?: string };

export default function Dashboard({ metrics = [], activity }: { metrics?: Metric[]; activity?: Activity[] }) {
    const { t } = useI18n();
    return (
        <AppShell title="Dashboard">
            <PageContainer>
                <PageHeader title={t('Dashboard')} />
                {metrics.length > 0 ? (
                    <DashboardGrid>
                        {metrics.map((metric) => (
                            <StatsCard key={metric.label} {...metric} label={t(metric.label)} />
                        ))}
                    </DashboardGrid>
                ) : (
                    <EmptyState
                        title={t('No metrics available')}
                        description={t('Metrics appear when you have access to a reporting module.')}
                    />
                )}
                {activity && (
                    <ChartCard title={t('Recent activity')}>
                        <ActivityTimeline items={activity} />
                    </ChartCard>
                )}
            </PageContainer>
        </AppShell>
    );
}
