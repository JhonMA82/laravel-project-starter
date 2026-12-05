import { Head, Link, useForm, usePage } from '@inertiajs/react';
import { LayoutDashboard } from 'lucide-react';
import type { FormEvent } from 'react';
import { useEffect } from 'react';
import { FormField, ResourceForm } from '@/components/enterprise';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { useI18n } from '@/studio/i18n';

type Mode = 'login' | 'register' | 'forgot' | 'reset' | 'expired' | 'verify' | 'two-factor';
type PageProps = { mode: Mode; email?: string; token?: string; registration?: boolean; social_login?: boolean };

const pages = {
    login: {
        title: 'Sign in',
        description: 'Enter your account details to continue.',
        action: 'Sign in',
        endpoint: '/login',
    },
    register: {
        title: 'Create your account',
        description: 'Use an email address you can access.',
        action: 'Create account',
        endpoint: '/register',
    },
    forgot: {
        title: 'Reset your password',
        description: 'We’ll send a password reset link to your email address.',
        action: 'Send reset link',
        endpoint: '/forgot-password',
    },
    reset: {
        title: 'Choose a new password',
        description: 'Enter and confirm your new password.',
        action: 'Reset password',
        endpoint: '/reset-password',
    },
    expired: {
        title: 'Reset link expired',
        description: 'Request a new link to reset your password.',
        action: 'Request a new link',
        endpoint: '/forgot-password',
    },
    verify: {
        title: 'Verify your email',
        description: 'Open the verification link sent to your address.',
        action: 'Resend verification email',
        endpoint: '/email/verification-notification',
    },
    'two-factor': {
        title: 'Two-factor verification',
        description: 'Enter the six-digit code sent to your email address.',
        action: 'Verify code',
        endpoint: '/two-factor',
    },
} satisfies Record<Mode, { title: string; description: string; action: string; endpoint: string }>;

export default function Auth({ mode, email = '', token = '', registration = false, social_login = false }: PageProps) {
    const { status } = usePage<{ status?: string }>().props;
    const { locale, t } = useI18n();
    useEffect(() => {
        document.documentElement.lang = locale;
    }, [locale]);
    const form = useForm({
        name: '',
        email,
        token,
        password: '',
        password_confirmation: '',
        remember: false,
        code: '',
    });
    const page = pages[mode];

    function submit(event: FormEvent) {
        event.preventDefault();
        form.post(page.endpoint, { onFinish: () => form.reset('password', 'password_confirmation') });
    }

    return (
        <main className="flex min-h-screen items-center justify-center bg-muted/35 p-6">
            <Head title={t(page.title)} />
            <div className="grid w-full max-w-sm gap-6">
                <Link href="/" className="mx-auto flex items-center gap-2 text-sm font-medium">
                    <span className="grid size-7 place-items-center rounded-md bg-primary text-primary-foreground">
                        <LayoutDashboard aria-hidden className="size-4" />
                    </span>
                    Laravel Studio
                </Link>
                <Card>
                    <CardHeader>
                        <CardTitle className="text-xl">{t(page.title)}</CardTitle>
                        <CardDescription>{t(page.description)}</CardDescription>
                    </CardHeader>
                    <CardContent className="grid gap-4">
                        {status && (
                            <p role="status" className="rounded-md border border-primary/25 bg-primary/10 p-3 text-sm">
                                {t(status)}
                            </p>
                        )}
                        {mode === 'expired' ? (
                            <Button asChild>
                                <Link href={page.endpoint}>{t(page.action)}</Link>
                            </Button>
                        ) : (
                            <ResourceForm onSubmit={submit} processing={form.processing} submit={t(page.action)}>
                                {mode === 'register' && (
                                    <FormField id="name" label={t('Name')} error={form.errors.name}>
                                        <Input
                                            id="name"
                                            autoComplete="name"
                                            required
                                            value={form.data.name}
                                            onChange={(e) => form.setData('name', e.target.value)}
                                        />
                                    </FormField>
                                )}
                                {mode === 'verify' || mode === 'two-factor' ? (
                                    <p className="break-all text-sm font-medium">{email}</p>
                                ) : (
                                    <FormField id="email" label={t('Email')} error={form.errors.email}>
                                        <Input
                                            id="email"
                                            autoComplete="username"
                                            type="email"
                                            required
                                            readOnly={mode === 'reset'}
                                            value={form.data.email}
                                            onChange={(e) => form.setData('email', e.target.value)}
                                        />
                                    </FormField>
                                )}
                                {mode === 'reset' && <input type="hidden" name="token" value={token} />}
                                {mode === 'two-factor' && (
                                    <FormField id="code" label={t('Verification code')} error={form.errors.code}>
                                        <Input
                                            id="code"
                                            autoComplete="one-time-code"
                                            inputMode="numeric"
                                            pattern="[0-9]{6}"
                                            maxLength={6}
                                            required
                                            value={form.data.code}
                                            onChange={(e) => form.setData('code', e.target.value)}
                                        />
                                    </FormField>
                                )}
                                {(mode === 'login' || mode === 'register' || mode === 'reset') && (
                                    <FormField id="password" label={t('Password')} error={form.errors.password}>
                                        <Input
                                            id="password"
                                            autoComplete={mode === 'login' ? 'current-password' : 'new-password'}
                                            type="password"
                                            required
                                            value={form.data.password}
                                            onChange={(e) => form.setData('password', e.target.value)}
                                        />
                                    </FormField>
                                )}
                                {(mode === 'register' || mode === 'reset') && (
                                    <FormField
                                        id="password-confirmation"
                                        label={t('Confirm password')}
                                        error={form.errors.password_confirmation}
                                    >
                                        <Input
                                            id="password-confirmation"
                                            autoComplete="new-password"
                                            type="password"
                                            required
                                            value={form.data.password_confirmation}
                                            onChange={(e) => form.setData('password_confirmation', e.target.value)}
                                        />
                                    </FormField>
                                )}
                                {mode === 'login' && (
                                    <label className="flex items-center gap-2 text-sm">
                                        <input
                                            type="checkbox"
                                            checked={form.data.remember}
                                            onChange={(e) => form.setData('remember', e.target.checked)}
                                        />{' '}
                                        {t('Remember me')}
                                    </label>
                                )}
                            </ResourceForm>
                        )}
                        {(mode === 'login' || mode === 'register') && social_login && (
                            <div className="grid gap-2 border-t pt-4">
                                <p className="text-center text-xs text-muted-foreground">
                                    {t('Or continue with a provider')}
                                </p>
                                {(['github', 'google', 'microsoft'] as const).map((provider) => (
                                    <Button key={provider} variant="outline" asChild>
                                        <a href={`/auth/${provider}`}>
                                            {provider[0].toUpperCase() + provider.slice(1)}
                                        </a>
                                    </Button>
                                ))}
                            </div>
                        )}
                        <nav
                            className="flex flex-wrap gap-3 text-sm text-muted-foreground"
                            aria-label={t('Account options')}
                        >
                            {mode === 'login' ? (
                                <>
                                    <Link className="underline" href="/forgot-password">
                                        {t('Forgot password?')}
                                    </Link>
                                    {registration && (
                                        <Link className="underline" href="/register">
                                            {t('Create account')}
                                        </Link>
                                    )}
                                </>
                            ) : mode === 'verify' ? (
                                <Link className="underline" href="/logout" method="post" as="button">
                                    {t('Sign out')}
                                </Link>
                            ) : mode === 'two-factor' ? (
                                <a className="underline" href="/two-factor/cancel">
                                    {t('Cancel sign-in')}
                                </a>
                            ) : (
                                <Link className="underline" href="/login">
                                    {t('Back to sign in')}
                                </Link>
                            )}
                        </nav>
                    </CardContent>
                </Card>
            </div>
        </main>
    );
}
