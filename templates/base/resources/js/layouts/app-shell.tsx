import { Head, Link, router, usePage } from '@inertiajs/react';
import {
    Bell,
    Building2,
    ChevronDown,
    ChevronsUpDown,
    Command as SearchIcon,
    FileText,
    Globe,
    LayoutDashboard,
    LogOut,
    Moon,
    PanelTop,
    Settings,
    Shield,
    Sun,
    Users,
} from 'lucide-react';
import type { CSSProperties, ReactNode } from 'react';
import { Fragment, useEffect, useState } from 'react';
import { Button } from '@/components/ui/button';
import {
    Breadcrumb,
    BreadcrumbItem,
    BreadcrumbLink,
    BreadcrumbList,
    BreadcrumbPage,
    BreadcrumbSeparator,
} from '@/components/ui/breadcrumb';
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible';
import {
    CommandDialog,
    CommandEmpty,
    CommandGroup,
    CommandInput,
    CommandItem,
    CommandList,
} from '@/components/ui/command';
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuItem,
    DropdownMenuLabel,
    DropdownMenuSeparator,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { Separator } from '@/components/ui/separator';
import {
    Sidebar,
    SidebarContent,
    SidebarFooter,
    SidebarGroup,
    SidebarGroupContent,
    SidebarHeader,
    SidebarInset,
    SidebarMenu,
    SidebarMenuButton,
    SidebarMenuItem,
    SidebarMenuSub,
    SidebarMenuSubButton,
    SidebarMenuSubItem,
    SidebarProvider,
    SidebarRail,
    SidebarTrigger,
} from '@/components/ui/sidebar';
import { TooltipProvider } from '@/components/ui/tooltip';
import { useAppearance, type Appearance } from '@/studio/appearance';
import { useStarter, type NavigationItem } from '@/studio/context';
import { useI18n } from '@/studio/i18n';
import { THEME_PRESET_OPTIONS } from '@/studio/theme';

const icons = {
    dashboard: LayoutDashboard,
    users: Users,
    roles: Shield,
    files: FileText,
    organizations: Building2,
    settings: Settings,
    notifications: Bell,
};

type Crumb = { label: string; href?: string };

function NavLink({ item, current }: { item: NavigationItem; current: string }) {
    const { t } = useI18n();
    const label = t(item.label);
    const Icon = icons[item.icon as keyof typeof icons] ?? PanelTop;
    const active = current === item.href || (item.href !== '/' && current.startsWith(`${item.href}/`));
    if (!item.children?.length) {
        return (
            <SidebarMenuItem>
                <SidebarMenuButton asChild isActive={active} tooltip={label}>
                    <Link href={item.href} aria-current={active ? 'page' : undefined}>
                        <Icon />
                        <span>{label}</span>
                    </Link>
                </SidebarMenuButton>
            </SidebarMenuItem>
        );
    }

    return (
        <Collapsible
            defaultOpen={active || item.children.some((child) => current.startsWith(child.href))}
            className="group/collapsible"
            asChild
        >
            <SidebarMenuItem>
                <CollapsibleTrigger asChild>
                    <SidebarMenuButton tooltip={label}>
                        <Icon />
                        <span>{label}</span>
                        <ChevronDown className="ml-auto" />
                    </SidebarMenuButton>
                </CollapsibleTrigger>
                <CollapsibleContent>
                    <SidebarMenuSub>
                        {item.children.map((child) => (
                            <SidebarMenuSubItem key={child.href}>
                                <SidebarMenuSubButton asChild isActive={current === child.href}>
                                    <Link href={child.href} aria-current={current === child.href ? 'page' : undefined}>
                                        {t(child.label)}
                                    </Link>
                                </SidebarMenuSubButton>
                            </SidebarMenuSubItem>
                        ))}
                    </SidebarMenuSub>
                </CollapsibleContent>
            </SidebarMenuItem>
        </Collapsible>
    );
}

export function CommandPalette({ navigation }: { navigation: NavigationItem[] }) {
    const { t } = useI18n();
    const [open, setOpen] = useState(false);
    useEffect(() => {
        const onKey = (event: KeyboardEvent) => {
            if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === 'k') {
                event.preventDefault();
                setOpen((value) => !value);
            }
        };
        window.addEventListener('keydown', onKey);
        return () => window.removeEventListener('keydown', onKey);
    }, []);

    return (
        <>
            <Button onClick={() => setOpen(true)} variant="ghost" aria-label={t('Search pages')}>
                <SearchIcon />
                <span className="hidden sm:inline">{t('Search')}</span>
                <kbd className="hidden rounded border px-1 text-xs text-muted-foreground lg:inline">Ctrl K</kbd>
            </Button>
            <CommandDialog
                open={open}
                onOpenChange={setOpen}
                title={t('Search pages')}
                description={t('Find a page you can access')}
            >
                <CommandInput placeholder={t('Search pages…')} />
                <CommandList>
                    <CommandEmpty>{t('No available page matches.')}</CommandEmpty>
                    <CommandGroup heading={t('Navigation')}>
                        {navigation
                            .flatMap((item) => [item, ...(item.children ?? [])])
                            .map((item) => (
                                <CommandItem
                                    key={item.href}
                                    value={`${item.label} ${item.href}`}
                                    onSelect={() => {
                                        setOpen(false);
                                        router.visit(item.href);
                                    }}
                                >
                                    {t(item.label)}
                                </CommandItem>
                            ))}
                    </CommandGroup>
                </CommandList>
            </CommandDialog>
        </>
    );
}

export function OrganizationSwitcher() {
    const { organizations, tenant } = useStarter();
    const { t } = useI18n();
    if (!organizations?.length) return null;
    return (
        <DropdownMenu>
            <DropdownMenuTrigger asChild>
                <Button variant="outline" aria-label={t('Switch organization')}>
                    <Building2 />
                    <span className="hidden max-w-40 truncate sm:inline">{tenant?.name ?? t('Organization')}</span>
                    <ChevronsUpDown />
                </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end">
                <DropdownMenuLabel>{t('Organizations')}</DropdownMenuLabel>
                {organizations.map((organization) => (
                    <DropdownMenuItem
                        key={organization.id}
                        disabled={organization.id === tenant?.id}
                        onSelect={() => router.post('/organizations/switch', { organization_id: organization.id })}
                    >
                        {organization.name}
                    </DropdownMenuItem>
                ))}
            </DropdownMenuContent>
        </DropdownMenu>
    );
}

export function UserMenu() {
    const { navigation, user } = useStarter();
    const { t } = useI18n();
    const profile = navigation?.find((item) => item.href === '/settings/account');
    if (!user) return null;
    return (
        <DropdownMenu>
            <DropdownMenuTrigger asChild>
                <Button variant="ghost" aria-label={t('Account menu')}>
                    <span className="flex size-6 items-center justify-center rounded-md bg-muted text-xs font-semibold">
                        {user.name.trim().at(0)?.toUpperCase() || '?'}
                    </span>
                    <span className="hidden max-w-32 truncate sm:inline">{user.name}</span>
                </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end">
                <DropdownMenuLabel>
                    <div>{user.name}</div>
                    <div className="font-normal text-muted-foreground">{user.email}</div>
                </DropdownMenuLabel>
                <DropdownMenuSeparator />
                {profile && (
                    <DropdownMenuItem asChild>
                        <Link href={profile.href}>
                            <Settings />
                            {t('Settings')}
                        </Link>
                    </DropdownMenuItem>
                )}
                <DropdownMenuItem onSelect={() => router.post('/logout')}>
                    <LogOut />
                    {t('Sign out')}
                </DropdownMenuItem>
            </DropdownMenuContent>
        </DropdownMenu>
    );
}

export function Breadcrumbs({ items }: { items: Crumb[] }) {
    const { t } = useI18n();
    return (
        <Breadcrumb>
            <BreadcrumbList>
                {items.map((item, index) => (
                    <Fragment key={`${item.label}-${index}`}>
                        {index > 0 && <BreadcrumbSeparator />}
                        <BreadcrumbItem>
                            {item.href ? (
                                <BreadcrumbLink asChild>
                                    <Link href={item.href}>{t(item.label)}</Link>
                                </BreadcrumbLink>
                            ) : (
                                <BreadcrumbPage>{t(item.label)}</BreadcrumbPage>
                            )}
                        </BreadcrumbItem>
                    </Fragment>
                ))}
            </BreadcrumbList>
        </Breadcrumb>
    );
}

function AppearanceControls({
    appearance,
    change,
}: {
    appearance: Appearance;
    change: <K extends keyof Appearance>(key: K, value: Appearance[K]) => void;
}) {
    const { t } = useI18n();
    const fields = [
        { key: 'mode', label: t('Color mode'), values: ['system', 'light', 'dark'] },
        { key: 'variant', label: t('Sidebar'), values: ['sidebar', 'inset', 'floating'] },
        { key: 'collapse', label: t('Collapse'), values: ['icon', 'offcanvas'] },
        { key: 'width', label: t('Content width'), values: ['centered', 'full-width'] },
        { key: 'navbar', label: t('Header'), values: ['sticky', 'scroll'] },
        { key: 'font', label: t('Typeface'), values: ['geist', 'geist-mono', 'geist-serif'] },
        { key: 'density', label: t('Density'), values: ['comfortable', 'compact'] },
    ] as const;
    return (
        <DropdownMenu>
            <DropdownMenuTrigger asChild>
                <Button variant="ghost" size="icon" aria-label={t('Appearance settings')}>
                    <Settings />
                </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end" className="min-w-56">
                <DropdownMenuLabel>{t('Appearance')}</DropdownMenuLabel>
                <div className="grid gap-2 px-2 py-1.5">
                    <label className="grid gap-1 text-xs">
                        {t('Theme')}
                        <select
                            className="rounded border bg-background p-1"
                            value={appearance.preset}
                            onChange={(event) => change('preset', event.target.value as Appearance['preset'])}
                        >
                            {THEME_PRESET_OPTIONS.map((preset) => (
                                <option key={preset.value} value={preset.value}>
                                    {preset.label}
                                </option>
                            ))}
                        </select>
                    </label>
                    {fields.map(({ key, label, values }) => (
                        <label key={key} className="grid gap-1 text-xs">
                            {label}
                            <select
                                className="rounded border bg-background p-1"
                                value={appearance[key]}
                                onChange={(event) => change(key, event.target.value as Appearance[typeof key])}
                            >
                                {values.map((value) => (
                                    <option key={value} value={value}>
                                        {t(value)}
                                    </option>
                                ))}
                            </select>
                        </label>
                    ))}
                </div>
            </DropdownMenuContent>
        </DropdownMenu>
    );
}

function NotificationShortcut({ navigation }: { navigation: NavigationItem[] }) {
    const { notifications, unread_notifications } = useStarter();
    const { t } = useI18n();
    const href = navigation.find((item) => item.href === '/notifications')?.href;
    const count =
        (typeof notifications === 'number' ? notifications : notifications?.unread) ?? unread_notifications ?? 0;
    return href ? (
        <Button asChild variant="ghost" size="icon">
            <Link
                className="relative"
                href={href}
                aria-label={count > 0 ? `${t('Notifications')} (${count})` : t('Notifications')}
            >
                <Bell />
                {count > 0 && (
                    <span aria-hidden="true" className="absolute end-0 top-0 size-2 rounded-full bg-primary" />
                )}
            </Link>
        </Button>
    ) : null;
}

function LanguageSwitcher() {
    const { appearance } = useStarter();
    const { locale, t } = useI18n();
    const change = (next: 'en' | 'es' | 'es-MX') => {
        router.patch(
            '/settings/appearance',
            {
                theme: appearance?.theme ?? 'system',
                locale: next,
                timezone: appearance?.timezone ?? 'UTC',
            },
            { preserveScroll: true },
        );
    };
    return (
        <DropdownMenu>
            <DropdownMenuTrigger asChild>
                <Button variant="ghost" size="icon" aria-label={t('Locale')}>
                    <Globe />
                </Button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end">
                <DropdownMenuLabel>{t('Locale')}</DropdownMenuLabel>
                <DropdownMenuItem disabled={locale === 'en'} onSelect={() => change('en')}>
                    English
                </DropdownMenuItem>
                <DropdownMenuItem disabled={locale === 'es'} onSelect={() => change('es')}>
                    Español
                </DropdownMenuItem>
                <DropdownMenuItem disabled={locale === 'es-MX'} onSelect={() => change('es-MX')}>
                    Español (México)
                </DropdownMenuItem>
            </DropdownMenuContent>
        </DropdownMenu>
    );
}

export default function AppShell({
    children,
    title,
    breadcrumbs,
}: {
    children: ReactNode;
    title?: string;
    breadcrumbs?: Crumb[];
}) {
    const { user, navigation = [], appearance: serverAppearance } = useStarter();
    const { locale, t } = useI18n();
    const page = usePage<{ name?: string }>();
    const current = page.url.split('?')[0];
    const { appearance, change } = useAppearance(serverAppearance?.theme);
    const brand = page.props.name ?? 'Rust Admin Starter';
    const home = navigation.find((item) => item.href === '/dashboard')?.href ?? '/';
    const crumbs = breadcrumbs ?? (title ? [{ label: title }] : []);

    useEffect(() => {
        document.documentElement.lang = locale;
    }, [locale]);

    return (
        <TooltipProvider>
            {title && <Head title={t(title)} />}
            <a
                className="sr-only focus:not-sr-only focus:fixed focus:z-60 focus:m-2 focus:rounded-md focus:bg-background focus:p-3"
                href="#main-content"
            >
                {t('Skip to content')}
            </a>
            <SidebarProvider style={{ '--sidebar-width': 'calc(var(--spacing) * 68)' } as CSSProperties}>
                <Sidebar variant={appearance.variant} collapsible={appearance.collapse}>
                    <SidebarHeader>
                        <SidebarMenu>
                            <SidebarMenuItem>
                                <SidebarMenuButton asChild tooltip={brand} size="lg">
                                    <Link href={home}>
                                        <LayoutDashboard />
                                        <span className="truncate text-base font-semibold">{brand}</span>
                                    </Link>
                                </SidebarMenuButton>
                            </SidebarMenuItem>
                        </SidebarMenu>
                    </SidebarHeader>
                    <SidebarContent>
                        <SidebarGroup>
                            <SidebarGroupContent>
                                <SidebarMenu>
                                    {navigation.map((item) => (
                                        <NavLink key={item.href} item={item} current={current} />
                                    ))}
                                </SidebarMenu>
                            </SidebarGroupContent>
                        </SidebarGroup>
                    </SidebarContent>
                    <SidebarFooter>{user && <UserMenu />}</SidebarFooter>
                    <SidebarRail />
                </Sidebar>
                <SidebarInset className="min-w-0 overflow-x-clip peer-data-[variant=inset]:border">
                    <header className="flex h-12 shrink-0 items-center gap-2 border-b bg-background/95 px-3 backdrop-blur-sm [html[data-navbar-style=sticky]_&]:sticky [html[data-navbar-style=sticky]_&]:top-0 [html[data-navbar-style=sticky]_&]:z-20 md:px-6">
                        <SidebarTrigger />
                        <Separator
                            orientation="vertical"
                            className="mx-1 data-[orientation=vertical]:h-4 data-[orientation=vertical]:self-center"
                        />
                        <div className="hidden min-w-0 md:block">
                            <Breadcrumbs items={crumbs} />
                        </div>
                        <div className="ml-auto flex items-center gap-0.5 sm:gap-2">
                            <CommandPalette navigation={navigation} />
                            <OrganizationSwitcher />
                            <NotificationShortcut navigation={navigation} />
                            <LanguageSwitcher />
                            <AppearanceControls appearance={appearance} change={change} />
                            <Button
                                onClick={() =>
                                    change(
                                        'mode',
                                        document.documentElement.classList.contains('dark') ? 'light' : 'dark',
                                    )
                                }
                                variant="ghost"
                                size="icon"
                                aria-label={t('Toggle theme')}
                            >
                                <Sun className="dark:hidden" />
                                <Moon className="hidden dark:block" />
                            </Button>
                        </div>
                    </header>
                    <div
                        id="main-content"
                        className="min-h-0 min-w-0 flex-1 overflow-x-hidden p-4 has-data-[content-padding=false]:p-0 [html[data-content-layout=centered]_&]:mx-auto [html[data-content-layout=centered]_&]:w-full [html[data-content-layout=centered]_&]:max-w-screen-2xl md:p-6 md:has-data-[content-padding=false]:p-0"
                        tabIndex={-1}
                    >
                        {children}
                    </div>
                </SidebarInset>
            </SidebarProvider>
        </TooltipProvider>
    );
}
