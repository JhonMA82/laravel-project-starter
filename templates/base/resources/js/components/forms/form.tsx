import { router } from '@inertiajs/react';
import { AlertCircle, LoaderCircle, Search } from 'lucide-react';
import type { ChangeEvent, ComponentProps, FormEventHandler, ReactNode } from 'react';
import { useEffect, useId } from 'react';
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import type { Heading, SelectOption } from '../application/types';
import { useI18n } from '@/studio/i18n';

export function SearchInput({ label = 'Search', ...props }: ComponentProps<typeof Input> & { label?: string }) {
    const { t } = useI18n();
    const text = t(label);
    return (
        <label className="relative block">
            <span className="sr-only">{text}</span>
            <Search
                aria-hidden="true"
                className="pointer-events-none absolute start-2 top-2 size-4 text-muted-foreground"
            />
            <Input type="search" className="ps-8" placeholder={text} {...props} />
        </label>
    );
}

export function ResourceForm({
    onSubmit,
    processing,
    children,
    submit = 'Save',
}: {
    onSubmit: FormEventHandler;
    processing: boolean;
    children: ReactNode;
    submit?: string;
}) {
    const { t } = useI18n();
    return (
        <form onSubmit={onSubmit} className="space-y-4" aria-busy={processing}>
            {children}
            <Button type="submit" disabled={processing}>
                {processing && <LoaderCircle className="animate-spin" />}
                {t(submit)}
            </Button>
        </form>
    );
}

export function FormField({
    id,
    label,
    error,
    children,
}: {
    id: string;
    label: string;
    error?: string;
    children: ReactNode;
}) {
    const { t } = useI18n();
    return (
        <div className="grid gap-1.5">
            <label className="text-sm font-medium" htmlFor={id}>
                {label}
            </label>
            {children}
            {error && (
                <p id={`${id}-error`} className="text-sm text-destructive" role="alert">
                    {t(error)}
                </p>
            )}
        </div>
    );
}

export function FormSection({ title, description, children }: Heading & { children: ReactNode }) {
    return (
        <fieldset className="space-y-3 rounded-lg border p-4">
            <legend className="px-1 font-medium">{title}</legend>
            {description && <p className="text-sm text-muted-foreground">{description}</p>}
            {children}
        </fieldset>
    );
}

export function FormErrors({ errors }: { errors: Record<string, string | undefined> }) {
    const { t } = useI18n();
    const messages = Object.entries(errors).filter(([, value]) => value);
    return messages.length ? (
        <Alert variant="destructive" role="alert">
            <AlertCircle />
            <AlertTitle>{t('Correct the highlighted fields')}</AlertTitle>
            <AlertDescription>
                <ul className="list-inside list-disc">
                    {messages.map(([name, value]) => (
                        <li key={name}>{t(value ?? '')}</li>
                    ))}
                </ul>
            </AlertDescription>
        </Alert>
    ) : null;
}

type DateRange = { from: string; to: string };

export function DateRangePicker({ value, onChange }: { value: DateRange; onChange: (range: DateRange) => void }) {
    const { t } = useI18n();
    return (
        <div className="flex flex-wrap gap-2">
            <label className="grid gap-1 text-sm">
                {t('From')}
                <Input
                    type="date"
                    max={value.to || undefined}
                    value={value.from}
                    onChange={(event) => onChange({ ...value, from: event.target.value })}
                />
            </label>
            <label className="grid gap-1 text-sm">
                {t('To')}
                <Input
                    type="date"
                    min={value.from || undefined}
                    value={value.to}
                    onChange={(event) => onChange({ ...value, to: event.target.value })}
                />
            </label>
        </div>
    );
}

export const DateRangeFilter = DateRangePicker;

export function Combobox({
    label,
    options,
    value,
    onChange,
}: {
    label: string;
    options: SelectOption[];
    value: string;
    onChange: (value: string) => void;
}) {
    const id = useId();
    return (
        <label className="grid gap-1 text-sm">
            {label}
            <Input list={id} value={value} onChange={(event) => onChange(event.target.value)} />
            <datalist id={id}>
                {options.map((option) => (
                    <option key={option.value} value={option.value}>
                        {option.label}
                    </option>
                ))}
            </datalist>
        </label>
    );
}

export function MultiSelect({
    label,
    options,
    selected,
    onChange,
}: {
    label: string;
    options: SelectOption[];
    selected: string[];
    onChange: (selected: string[]) => void;
}) {
    return (
        <fieldset className="grid gap-1">
            <legend className="mb-1 text-sm font-medium">{label}</legend>
            {options.map((option) => (
                <label key={option.value} className="text-sm">
                    <input
                        type="checkbox"
                        checked={selected.includes(option.value)}
                        onChange={(event) =>
                            onChange(
                                event.target.checked
                                    ? [...selected, option.value]
                                    : selected.filter((value) => value !== option.value),
                            )
                        }
                    />{' '}
                    {option.label}
                </label>
            ))}
        </fieldset>
    );
}

export function FileUploader({
    accept,
    multiple,
    onChange,
}: {
    accept?: string;
    multiple?: boolean;
    onChange: (files: File[]) => void;
}) {
    const { t } = useI18n();
    function select(event: ChangeEvent<HTMLInputElement>) {
        onChange(Array.from(event.target.files ?? []));
    }
    return (
        <label className="grid gap-1 text-sm">
            {multiple ? t('Choose files') : t('Choose file')}
            <Input type="file" accept={accept} multiple={multiple} onChange={select} />
        </label>
    );
}

export function UnsavedChangesGuard({ dirty }: { dirty: boolean }) {
    const { t } = useI18n();
    useEffect(() => {
        if (!dirty) return;
        const unload = (event: BeforeUnloadEvent) => event.preventDefault();
        window.addEventListener('beforeunload', unload);
        const off = router.on('before', ({ detail }) => {
            if (detail.visit.method === 'get') return window.confirm(t('Leave without saving changes?'));
        });
        return () => {
            off();
            window.removeEventListener('beforeunload', unload);
        };
    }, [dirty, t]);
    return null;
}
