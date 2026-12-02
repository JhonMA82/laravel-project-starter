import { Link, router, useForm, usePage } from '@inertiajs/react';
import { useState } from 'react';
import {
    DataTable,
    DataTableFilters,
    DataTablePagination,
    DataTableToolbar,
    FormField,
    FormSection,
    PageContainer,
    PageHeader,
    ResourceForm,
    SearchInput,
    StatusBadge,
} from '@/components/enterprise';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import AppShell from '@/layouts/app-shell';
import { RoleAssignment, type Assigned, type Member, type Role } from './Roles';

type Props = {
    users: Member[];
    roles: Role[];
    assigned: Assigned;
    protected: number[];
    page: number;
    total: number;
    search: string;
    statusFilter: string;
    sort: string;
    actorId: number;
    manageRoles: boolean;
    manageUsers: boolean;
};

function UserEditor({ user, close }: { user?: Member; close: () => void }) {
    const form = useForm({ name: user?.name ?? '', email: user?.email ?? '', active: user?.active ?? true });
    return (
        <FormSection title={user ? 'Edit user' : 'Invite user'}>
            <ResourceForm
                processing={form.processing}
                submit={user ? 'Save user' : 'Send invitation'}
                onSubmit={(event) => {
                    event.preventDefault();
                    if (user) form.patch(`/admin/users/${user.id}`, { onSuccess: close });
                    else form.post('/admin/users', { onSuccess: close });
                }}
            >
                <FormField id="user-name" label="Name" error={form.errors.name}>
                    <Input
                        id="user-name"
                        required
                        value={form.data.name}
                        onChange={(e) => form.setData('name', e.target.value)}
                    />
                </FormField>
                {!user && (
                    <FormField id="user-email" label="Email" error={form.errors.email}>
                        <Input
                            id="user-email"
                            required
                            type="email"
                            value={form.data.email}
                            onChange={(e) => form.setData('email', e.target.value)}
                        />
                    </FormField>
                )}
                {user && (
                    <label className="flex items-center gap-2 text-sm">
                        <input
                            type="checkbox"
                            checked={form.data.active}
                            onChange={(e) => form.setData('active', e.target.checked)}
                        />{' '}
                        Active account
                    </label>
                )}
                <Button type="button" variant="outline" onClick={close}>
                    Cancel
                </Button>
            </ResourceForm>
        </FormSection>
    );
}

export default function Users({
    users,
    roles,
    assigned,
    protected: protectedUsers,
    page,
    total,
    search,
    statusFilter,
    sort,
    actorId,
    manageRoles,
    manageUsers,
}: Props) {
    const [editing, setEditing] = useState<Member | 'new'>();
    const [roleUser, setRoleUser] = useState<Member>();
    const [draft, setDraft] = useState(search);
    const { status } = usePage<{ status?: string }>().props;
    const visit = (fields: { page?: number; status?: string; search?: string; sort?: string }) =>
        router.get(
            '/admin/users',
            { search, status: statusFilter, sort, page: 1, ...fields },
            { preserveState: true, preserveScroll: true },
        );

    return (
        <AppShell title="Users">
            <PageContainer>
                <PageHeader
                    title="Users"
                    description="Invite users, manage account status and assign roles."
                    actions={manageUsers && <Button onClick={() => setEditing('new')}>Invite user</Button>}
                />
                {status && (
                    <p role="status" className="rounded-md border bg-muted p-3 text-sm">
                        {status}
                    </p>
                )}
                {editing && (
                    <UserEditor
                        key={editing === 'new' ? 'new' : editing.id}
                        user={editing === 'new' ? undefined : editing}
                        close={() => setEditing(undefined)}
                    />
                )}
                {roleUser && (
                    <RoleAssignment
                        key={roleUser.id}
                        label={`Assign roles to ${roleUser.name}`}
                        endpoint={`/admin/users/${roleUser.id}/roles`}
                        roles={roles}
                        selected={assigned[roleUser.id] ?? []}
                        onSaved={() => setRoleUser(undefined)}
                    />
                )}
                <DataTableToolbar>
                    <form
                        className="flex gap-2"
                        onSubmit={(e) => {
                            e.preventDefault();
                            visit({ search: draft });
                        }}
                    >
                        <SearchInput label="Search users" value={draft} onChange={(e) => setDraft(e.target.value)} />
                        <Button variant="outline" type="submit">
                            Search
                        </Button>
                    </form>
                    <DataTableFilters
                        filters={[
                            {
                                key: 'status',
                                label: 'Status',
                                options: [
                                    { label: 'Active', value: 'active' },
                                    { label: 'Inactive', value: 'inactive' },
                                ],
                            },
                        ]}
                        values={{ status: statusFilter }}
                        onChange={(_key, value) => visit({ status: value })}
                    />
                    <label className="text-sm">
                        Sort{' '}
                        <select
                            className="rounded-md border bg-background px-2 py-1"
                            value={sort}
                            onChange={(e) => visit({ sort: e.target.value })}
                        >
                            <option value="name">Name</option>
                            <option value="email">Email</option>
                            <option value="id_desc">Newest first</option>
                        </select>
                    </label>
                </DataTableToolbar>
                <DataTable
                    rows={users}
                    getId={(user) => String(user.id)}
                    empty="No users match your filters"
                    columns={[
                        { key: 'name', name: 'Name', render: (user) => user.name },
                        { key: 'email', name: 'Email', render: (user) => user.email },
                        {
                            key: 'status',
                            name: 'Status',
                            render: (user) => (
                                <StatusBadge tone={user.active ? 'success' : 'neutral'}>
                                    {user.active ? 'Active' : 'Inactive'}
                                </StatusBadge>
                            ),
                        },
                        {
                            key: 'actions',
                            name: 'Actions',
                            render: (user) => (
                                <div className="flex flex-wrap gap-2">
                                    {user.id !== actorId && !protectedUsers.includes(user.id) && (
                                        <>
                                            {manageUsers && (
                                                <Button
                                                    variant="outline"
                                                    size="sm"
                                                    onClick={() => setEditing(user)}
                                                    aria-label={`Edit ${user.name}`}
                                                >
                                                    Edit
                                                </Button>
                                            )}
                                            {manageRoles && (
                                                <Button
                                                    variant="outline"
                                                    size="sm"
                                                    onClick={() => setRoleUser(user)}
                                                    aria-label={`Assign roles to ${user.name}`}
                                                >
                                                    Assign roles
                                                </Button>
                                            )}
                                        </>
                                    )}
                                    {manageRoles && (
                                        <Button asChild variant="ghost" size="sm">
                                            <Link href={`/audit?resource=user&resource_id=${user.id}`}>Activity</Link>
                                        </Button>
                                    )}
                                </div>
                            ),
                        },
                    ]}
                />
                <DataTablePagination
                    page={page}
                    pageCount={Math.ceil(total / 25)}
                    onPage={(next) => visit({ page: next })}
                />
            </PageContainer>
        </AppShell>
    );
}
