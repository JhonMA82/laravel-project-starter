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

type Metric = { label: string; value: number; href?: string };

export default function Dashboard({ metrics = [], activity }: { metrics?: Metric[]; activity?: Activity[] }) {
    return (
        <AppShell title="Dashboard">
            <PageContainer>
                <PageHeader title="Dashboard" />
                {metrics.length > 0 ? (
                    <DashboardGrid>
                        {metrics.map((metric) => (
                            <StatsCard key={metric.label} {...metric} />
                        ))}
                    </DashboardGrid>
                ) : (
                    <EmptyState
                        title="No metrics available"
                        description="Metrics appear when you have access to a reporting module."
                    />
                )}
                {activity && (
                    <ChartCard title="Recent activity">
                        <ActivityTimeline items={activity} />
                    </ChartCard>
                )}
            </PageContainer>
        </AppShell>
    );
}
