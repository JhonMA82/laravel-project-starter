import type { ReactNode } from 'react';
import type { Heading } from './types';

export function PageContainer({ children }: { children: ReactNode }) {
    return <div className="@container/main flex min-w-0 flex-col gap-4 md:gap-6">{children}</div>;
}

export function ResourceActions({ children }: { children: ReactNode }) {
    return <div className="flex flex-wrap items-center gap-2">{children}</div>;
}

export function PageHeader({ title, description, actions }: Heading) {
    return (
        <header className="flex flex-wrap items-end justify-between gap-3">
            <div className="space-y-1">
                <h1 className="text-2xl font-semibold tracking-tight md:text-3xl">{title}</h1>
                {description && <p className="text-sm text-muted-foreground">{description}</p>}
            </div>
            {actions && <ResourceActions>{actions}</ResourceActions>}
        </header>
    );
}

export function SectionHeader({ title, description, actions }: Heading) {
    return (
        <header className="flex flex-wrap items-start justify-between gap-2">
            <div>
                <h2 className="font-semibold tracking-tight">{title}</h2>
                {description && <p className="text-sm text-muted-foreground">{description}</p>}
            </div>
            {actions && <ResourceActions>{actions}</ResourceActions>}
        </header>
    );
}

export function ResourceDetail({ values }: { values: { label: string; value: ReactNode }[] }) {
    return (
        <dl className="grid gap-4 sm:grid-cols-2">
            {values.map(({ label, value }) => (
                <div key={label}>
                    <dt className="text-sm text-muted-foreground">{label}</dt>
                    <dd className="mt-1 break-words text-sm">{value}</dd>
                </div>
            ))}
        </dl>
    );
}
