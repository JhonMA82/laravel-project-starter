import { Head, Link } from '@inertiajs/react';
import { LayoutDashboard } from 'lucide-react';
import type { ReactNode } from 'react';
import { Separator } from '@/components/ui/separator';
import { useI18n } from '@/studio/i18n';

interface AuthShellProps {
    title: string;
    description?: string;
    variant?: 'split' | 'panel';
    children: ReactNode;
}

export default function AuthShell({ title, description, variant = 'panel', children }: AuthShellProps) {
    const { t } = useI18n();
    const split = variant === 'split';
    return (
        <main className={split ? 'flex min-h-svh' : 'grid min-h-svh gap-2 p-2 lg:grid-cols-2'}>
            <Head title={t(title)} />
            <aside
                className={
                    split
                        ? 'hidden w-1/3 flex-col items-center justify-center gap-4 bg-primary p-12 text-center text-primary-foreground lg:flex'
                        : 'relative order-2 hidden min-h-full flex-col justify-between rounded-3xl bg-primary p-10 text-primary-foreground lg:flex'
                }
            >
                <div className="space-y-3">
                    <LayoutDashboard className={split ? 'mx-auto size-12' : 'size-10'} aria-hidden="true" />
                    <p className={split ? 'text-4xl font-light' : 'text-2xl font-medium'}>Rust Admin Starter</p>
                    {split && <p className="text-sm opacity-80">{t('From domain to production.')}</p>}
                </div>
                {!split && (
                    <div className="space-y-3">
                        <Separator className="bg-primary-foreground/25" />
                        <p className="text-sm opacity-80">{t('From domain to production.')}</p>
                    </div>
                )}
            </aside>
            <section
                className={
                    split
                        ? 'flex w-full items-center justify-center px-6 py-12 lg:w-2/3'
                        : 'order-1 flex min-h-full items-center justify-center px-6 py-12'
                }
            >
                <div className="w-full max-w-sm space-y-6">
                    <Link href="/" className="inline-flex items-center gap-2 text-sm font-medium lg:hidden">
                        <LayoutDashboard className="size-4" />
                        Rust Admin Starter
                    </Link>
                    <header className="space-y-1">
                        <h1 className="text-2xl font-semibold tracking-tight">{t(title)}</h1>
                        {description && <p className="text-sm text-muted-foreground">{t(description)}</p>}
                    </header>
                    {children}
                </div>
            </section>
        </main>
    );
}
