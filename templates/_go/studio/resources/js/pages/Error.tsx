import { Head, Link } from '@inertiajs/react';
import { Button } from '@/components/ui/button';
import { ErrorState } from '@/components/enterprise';
import { useI18n } from '@/studio/i18n';

interface Props {
    error: { status: number; message: string };
}

export default function Error({ error }: Props) {
    const { t } = useI18n();
    return (
        <main className="grid min-h-svh place-items-center bg-background p-6">
            <Head title={String(error.status)} />
            <div className="w-full max-w-md">
                <ErrorState
                    title={String(error.status)}
                    description={error.message}
                    actions={
                        <Button asChild variant="outline">
                            <Link href="/">{t('Return home')}</Link>
                        </Button>
                    }
                />
            </div>
        </main>
    );
}
