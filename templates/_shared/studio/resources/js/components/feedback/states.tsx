import { AlertCircle, Inbox, LoaderCircle } from 'lucide-react';
import type { ReactNode } from 'react';
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Badge } from '@/components/ui/badge';
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/ui/empty';
import { Skeleton } from '@/components/ui/skeleton';
import type { Heading } from '../application/types';
import { useI18n } from '@/studio/i18n';

export function EmptyState({ title, description, actions }: Heading) {
    return (
        <Empty className="border">
            <EmptyHeader>
                <EmptyMedia variant="icon">
                    <Inbox />
                </EmptyMedia>
                <EmptyTitle>{title}</EmptyTitle>
                {description && <EmptyDescription>{description}</EmptyDescription>}
            </EmptyHeader>
            {actions && <EmptyContent>{actions}</EmptyContent>}
        </Empty>
    );
}

export function LoadingState({ label = 'Loading' }: { label?: string }) {
    const { t } = useI18n();
    return (
        <div className="flex items-center gap-2 text-sm text-muted-foreground" role="status">
            <LoaderCircle aria-hidden="true" className="size-4 animate-spin" />
            {t(label)}
        </div>
    );
}

export function ErrorState({ title, description, actions }: Heading) {
    return (
        <Alert variant="destructive" role="alert">
            <AlertCircle />
            <AlertTitle>{title}</AlertTitle>
            {description && <AlertDescription>{description}</AlertDescription>}
            {actions && <div className="mt-2">{actions}</div>}
        </Alert>
    );
}

export function SkeletonPage() {
    const { t } = useI18n();
    return (
        <div className="space-y-4" aria-busy="true" aria-label={t('Loading page')}>
            <Skeleton className="h-7 w-48" />
            <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
                {['first', 'second', 'third'].map((key) => (
                    <Skeleton key={key} className="h-28" />
                ))}
            </div>
            <Skeleton className="h-48" />
        </div>
    );
}

export function StatusBadge({
    children,
    tone = 'neutral',
}: {
    children: ReactNode;
    tone?: 'neutral' | 'success' | 'warning' | 'danger';
}) {
    const colors = {
        neutral: 'bg-muted text-muted-foreground',
        success: 'bg-emerald-500/15 text-emerald-800 dark:text-emerald-300',
        warning: 'bg-amber-500/15 text-amber-800 dark:text-amber-300',
        danger: 'bg-destructive/15 text-destructive',
    };
    return (
        <Badge variant="outline" className={colors[tone]}>
            {children}
        </Badge>
    );
}
