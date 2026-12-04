// Compatibility barrel. Pages keep importing from `@/components/enterprise`
// while the implementation lives in cohesive modules.
export * from './application/page';
export type { Heading, SelectOption } from './application/types';
export * from './authorization/permission-gate';
export * from './dashboards/dashboard';
export * from './data-tables/data-table';
export * from './feedback/confirm-dialog';
export * from './feedback/states';
export * from './forms/form';
export * from './notifications/notification-center';
