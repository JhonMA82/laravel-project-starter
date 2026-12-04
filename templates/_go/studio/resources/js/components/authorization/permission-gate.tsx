import type { ReactNode } from 'react';
import { useStarter } from '@/studio/context';

export function PermissionGate({ permission, children }: { permission: string; children: ReactNode }) {
    const { permissions = [] } = useStarter();
    return permissions.includes(permission) || permissions.includes('*') ? children : null;
}
