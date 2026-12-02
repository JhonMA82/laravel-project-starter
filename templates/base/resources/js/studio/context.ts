import { usePage } from '@inertiajs/react';

export interface NavigationItem {
    label: string;
    href: string;
    icon?: string;
    children?: NavigationItem[];
}

interface Organization {
    id: number;
    name: string;
}

export interface StarterContext {
    user?: { id: number; name: string; email: string } | null;
    permissions?: string[];
    tenant?: Organization | null;
    organizations?: Organization[];
    navigation?: NavigationItem[];
    appearance?: { theme: string; locale: string; timezone: string };
    notifications?: { unread: number } | number;
    unread_notifications?: number;
}

interface StarterProps {
    _starter?: StarterContext;
    [key: string]: unknown;
}

export function useStarter() {
    return usePage<StarterProps>().props._starter ?? {};
}
