export type Field = {
    name: string;
    label: string;
    kind:
        | 'string'
        | 'text'
        | 'email'
        | 'integer'
        | 'decimal'
        | 'boolean'
        | 'date'
        | 'datetime'
        | 'uuid'
        | 'enum'
        | 'json'
        | 'relation';
    required: boolean;
    filterable: boolean;
    sortable: boolean;
    options: string[];
};

export type Resource = {
    key: string;
    label: string;
    path: string;
    fields: Field[];
    can_create: boolean;
    can_update: boolean;
    can_delete: boolean;
    can_export: boolean;
};

export type Row = { id: number } & Record<string, string | number | boolean | null>;
export type PageInfo = { page: number; page_count: number; per_page: number; total: number };

export function display(value: Row[string] | undefined): string {
    if (value == null) return '—';
    return typeof value === 'boolean' ? (value ? 'Yes' : 'No') : String(value);
}

export function optionLabel(value: string): string {
    return value.replace(/[_-]/g, ' ').replace(/^./, (first) => first.toUpperCase());
}
