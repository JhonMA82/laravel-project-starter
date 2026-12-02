import { Link } from '@inertiajs/react';
import { ArrowRight } from 'lucide-react';
import { lazy, Suspense } from 'react';
import { EmptyState, PageContainer, PageHeader, SkeletonPage } from '@/components/enterprise';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import AppShell from '@/layouts/app-shell';

const screens = {
    academy: { label: 'Academy', View: lazy(() => import('@/studio/examples/academy/page')) },
    analytics: { label: 'Analytics', View: lazy(() => import('@/studio/examples/analytics/page')) },
    calendar: { label: 'Calendar', View: lazy(() => import('@/studio/examples/calendar/page')) },
    chat: { label: 'Chat', View: lazy(() => import('@/studio/examples/chat/page')) },
    'coming-soon': { label: 'Coming soon', View: lazy(() => import('@/studio/examples/coming-soon/page')) },
    crm: { label: 'CRM', View: lazy(() => import('@/studio/examples/crm/page')) },
    crypto: { label: 'Crypto', View: lazy(() => import('@/studio/examples/crypto/page')) },
    default: { label: 'General dashboard', View: lazy(() => import('@/studio/examples/default/page')) },
    ecommerce: { label: 'E-commerce', View: lazy(() => import('@/studio/examples/ecommerce/page')) },
    'file-manager': { label: 'File manager', View: lazy(() => import('@/studio/examples/file-manager/page')) },
    finance: { label: 'Finance', View: lazy(() => import('@/studio/examples/finance/page')) },
    hr: { label: 'Human resources', View: lazy(() => import('@/studio/examples/hr/page')) },
    infrastructure: { label: 'Infrastructure', View: lazy(() => import('@/studio/examples/infrastructure/page')) },
    invoice: { label: 'Invoice', View: lazy(() => import('@/studio/examples/invoice/page')) },
    kanban: { label: 'Kanban', View: lazy(() => import('@/studio/examples/kanban/page')) },
    logistics: { label: 'Logistics', View: lazy(() => import('@/studio/examples/logistics/page')) },
    mail: { label: 'Email', View: lazy(() => import('@/studio/examples/mail/page')) },
    'patient-monitoring': {
        label: 'Patient monitoring',
        View: lazy(() => import('@/studio/examples/patient-monitoring/page')),
    },
    productivity: { label: 'Productivity', View: lazy(() => import('@/studio/examples/productivity/page')) },
    products: { label: 'Products', View: lazy(() => import('@/studio/examples/products/page')) },
    profile: { label: 'Profile', View: lazy(() => import('@/studio/examples/profile/page')) },
    roles: { label: 'Roles', View: lazy(() => import('@/studio/examples/roles/page')) },
    tasks: { label: 'Tasks', View: lazy(() => import('@/studio/examples/tasks/page')) },
    users: { label: 'Users', View: lazy(() => import('@/studio/examples/users/page')) },
    'chat-full': { label: 'Chat workspace', View: lazy(() => import('@/studio/examples/chat-full/page')) },
    'mail-full': { label: 'Mail workspace', View: lazy(() => import('@/studio/examples/mail-full/page')) },
    'analytics-v1': { label: 'Analytics v1', View: lazy(() => import('@/studio/examples/analytics-v1/page')) },
    'crm-v1': { label: 'CRM v1', View: lazy(() => import('@/studio/examples/crm-v1/page')) },
    'default-v1': { label: 'General dashboard v1', View: lazy(() => import('@/studio/examples/default-v1/page')) },
    'finance-v1': { label: 'Finance v1', View: lazy(() => import('@/studio/examples/finance-v1/page')) },
} as const;

type Screen = keyof typeof screens;

const groups: Record<string, Screen[]> = {
    Dashboards: [
        'default',
        'analytics',
        'crm',
        'finance',
        'productivity',
        'ecommerce',
        'academy',
        'logistics',
        'infrastructure',
        'patient-monitoring',
        'crypto',
        'hr',
    ],
    'Operational views': [
        'file-manager',
        'products',
        'chat',
        'mail',
        'chat-full',
        'mail-full',
        'profile',
        'users',
        'roles',
        'calendar',
        'kanban',
        'tasks',
        'invoice',
    ],
    'Legacy dashboards': ['default-v1', 'analytics-v1', 'crm-v1', 'finance-v1'],
    Utility: ['coming-soon'],
};

export default function Studio({ screen }: { screen?: string }) {
    const selected = screen && Object.hasOwn(screens, screen) ? screens[screen as Screen] : undefined;
    const fullScreen = screen === 'chat-full' || screen === 'mail-full';
    return (
        <AppShell
            title="Studio gallery"
            breadcrumbs={
                selected ? [{ label: 'Studio gallery', href: '/studio' }, { label: selected.label }] : undefined
            }
        >
            <PageContainer>
                <PageHeader
                    title={selected?.label ?? 'Studio gallery'}
                    description="Studio Admin design examples using sample data."
                    actions={
                        selected ? (
                            <Button asChild variant="outline">
                                <Link href="/studio">All examples</Link>
                            </Button>
                        ) : null
                    }
                />
                {selected ? (
                    <>
                        <div>
                            <Badge variant="outline">Sample data</Badge>
                        </div>
                        <Suspense key={screen} fallback={<SkeletonPage />}>
                            <div className={fullScreen ? 'min-h-[36rem] overflow-hidden rounded-xl border' : 'min-w-0'}>
                                <selected.View />
                            </div>
                        </Suspense>
                    </>
                ) : screen ? (
                    <EmptyState title="Example not found" actions={<Link href="/studio">Browse examples</Link>} />
                ) : (
                    Object.entries(groups).map(([title, items]) => (
                        <section className="space-y-3" key={title}>
                            <h2 className="font-semibold">{title}</h2>
                            <div className="grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
                                {items.map((item) => (
                                    <Card key={item} size="sm">
                                        <CardHeader>
                                            <CardTitle>
                                                <Link
                                                    href={`/studio?screen=${item}`}
                                                    className="flex items-center justify-between gap-2 hover:underline"
                                                >
                                                    {screens[item].label}
                                                    <ArrowRight className="size-4" />
                                                </Link>
                                            </CardTitle>
                                            <CardDescription>Interactive design reference</CardDescription>
                                        </CardHeader>
                                    </Card>
                                ))}
                            </div>
                        </section>
                    ))
                )}
            </PageContainer>
        </AppShell>
    );
}
