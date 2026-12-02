import { router, useForm, usePage } from '@inertiajs/react';
import { useState } from 'react';
import {
    ConfirmDialog,
    DataTable,
    FormErrors,
    FormField,
    FormSection,
    MultiSelect,
    PageContainer,
    PageHeader,
    ResourceForm,
    StatusBadge,
} from '@/components/enterprise';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import AppShell from '@/layouts/app-shell';

export type Role = { id: number; name: string; permissions: string[]; protected: boolean };
export type Member = { id: number; name: string; email: string; active: boolean };
export type Assigned = Record<string, number[]>;

type Props = { roles: Role[]; endpoint: string; members: Member[]; assigned: Assigned };

export function RoleAssignment({
    label,
    endpoint,
    roles,
    selected,
    onSaved,
}: {
    label: string;
    endpoint: string;
    roles: Role[];
    selected: number[];
    onSaved: () => void;
}) {
    const form = useForm({ role_ids: selected });
    return (
        <FormSection title={label}>
            <ResourceForm
                processing={form.processing}
                submit="Save roles"
                onSubmit={(e) => {
                    e.preventDefault();
                    form.put(endpoint, { onSuccess: onSaved });
                }}
            >
                <FormErrors errors={form.errors} />
                <MultiSelect
                    label="Roles"
                    options={roles
                        .filter((role) => !role.protected)
                        .map((role) => ({ label: role.name, value: String(role.id) }))}
                    selected={form.data.role_ids.map(String)}
                    onChange={(value) => form.setData('role_ids', value.map(Number))}
                />
            </ResourceForm>
        </FormSection>
    );
}

function RoleEditor({ role, endpoint, close }: { role?: Role; endpoint: string; close: () => void }) {
    const form = useForm({ name: role?.name ?? '', permissions: role?.permissions ?? [] });
    return (
        <FormSection title={role ? 'Edit role' : 'Create role'}>
            <ResourceForm
                processing={form.processing}
                submit={role ? 'Save role' : 'Create role'}
                onSubmit={(event) => {
                    event.preventDefault();
                    if (role) form.patch(`${endpoint}/${role.id}`, { onSuccess: close });
                    else form.post(endpoint, { onSuccess: close });
                }}
            >
                <FormField id="role-name" label="Role name" error={form.errors.name}>
                    <Input
                        id="role-name"
                        required
                        maxLength={80}
                        value={form.data.name}
                        onChange={(e) => form.setData('name', e.target.value)}
                    />
                </FormField>
                <FormField id="role-permissions" label="Permissions" error={form.errors.permissions}>
                    <Input
                        id="role-permissions"
                        name="permissions"
                        placeholder="customers.read, audit.read"
                        defaultValue={form.data.permissions.join(', ')}
                        onChange={(e) =>
                            form.setData(
                                'permissions',
                                e.target.value
                                    .split(',')
                                    .map((value) => value.trim())
                                    .filter(Boolean),
                            )
                        }
                    />
                </FormField>
                <Button type="button" variant="outline" onClick={close}>
                    Cancel
                </Button>
            </ResourceForm>
        </FormSection>
    );
}

export default function Roles({ roles, endpoint, members, assigned }: Props) {
    const [editing, setEditing] = useState<Role | 'new'>();
    const [deleting, setDeleting] = useState<Role>();
    const [member, setMember] = useState<Member>();
    const { status } = usePage<{ status?: string }>().props;
    const title = endpoint.startsWith('/admin') ? 'Roles' : 'Organization roles';

    return (
        <AppShell title={title}>
            <PageContainer>
                <PageHeader
                    title={title}
                    description="Manage action permissions and assign roles."
                    actions={<Button onClick={() => setEditing('new')}>Create role</Button>}
                />
                {status && (
                    <p role="status" className="rounded-md border bg-muted p-3 text-sm">
                        {status}
                    </p>
                )}
                {editing && (
                    <RoleEditor
                        key={editing === 'new' ? 'new' : editing.id}
                        role={editing === 'new' ? undefined : editing}
                        endpoint={endpoint}
                        close={() => setEditing(undefined)}
                    />
                )}
                <DataTable
                    rows={roles}
                    getId={(role) => String(role.id)}
                    empty="No roles yet"
                    columns={[
                        { key: 'name', name: 'Role', render: (role) => role.name },
                        {
                            key: 'permissions',
                            name: 'Permissions',
                            render: (role) => (
                                <div className="flex flex-wrap gap-1">
                                    {role.permissions.map((permission) => (
                                        <StatusBadge key={permission}>
                                            {permission === '*' ? 'All platform permissions' : permission}
                                        </StatusBadge>
                                    ))}
                                </div>
                            ),
                        },
                        {
                            key: 'actions',
                            name: 'Actions',
                            render: (role) =>
                                role.protected ? (
                                    <StatusBadge>Protected</StatusBadge>
                                ) : (
                                    <div className="flex flex-wrap gap-2">
                                        <Button
                                            variant="outline"
                                            size="sm"
                                            onClick={() => setEditing(role)}
                                            aria-label={`Edit ${role.name}`}
                                        >
                                            Edit
                                        </Button>
                                        <Button
                                            variant="ghost"
                                            size="sm"
                                            onClick={() => setDeleting(role)}
                                            aria-label={`Delete ${role.name}`}
                                        >
                                            Delete
                                        </Button>
                                    </div>
                                ),
                        },
                    ]}
                />
                <ConfirmDialog
                    open={!!deleting}
                    setOpen={(open) => {
                        if (!open) setDeleting(undefined);
                    }}
                    title="Delete role?"
                    description="Assignments for this role will be removed."
                    onConfirm={() => {
                        if (deleting)
                            router.delete(`${endpoint}/${deleting.id}`, { onSuccess: () => setDeleting(undefined) });
                    }}
                />
                {members.length > 0 && (
                    <section className="grid gap-3">
                        <h2 className="font-semibold">Member assignments</h2>
                        {member && (
                            <RoleAssignment
                                key={member.id}
                                label={`Assign roles to ${member.name}`}
                                endpoint={`${endpoint}/members/${member.id}`}
                                roles={roles}
                                selected={assigned[member.id] ?? []}
                                onSaved={() => setMember(undefined)}
                            />
                        )}
                        <DataTable
                            rows={members}
                            getId={(record) => String(record.id)}
                            columns={[
                                { key: 'name', name: 'Member', render: (record) => record.name },
                                { key: 'email', name: 'Email', render: (record) => record.email },
                                {
                                    key: 'actions',
                                    name: 'Actions',
                                    render: (record) => (
                                        <Button variant="outline" size="sm" onClick={() => setMember(record)}>
                                            Assign roles
                                        </Button>
                                    ),
                                },
                            ]}
                        />
                    </section>
                )}
            </PageContainer>
        </AppShell>
    );
}
