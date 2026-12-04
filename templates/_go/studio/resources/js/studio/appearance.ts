import { useEffect, useState } from 'react';
import { THEME_PRESET_VALUES, type ThemeMode, type ThemePreset } from './theme';

export interface Appearance {
    mode: ThemeMode;
    preset: ThemePreset;
    variant: 'sidebar' | 'inset' | 'floating';
    collapse: 'icon' | 'offcanvas';
    width: 'centered' | 'full-width';
    navbar: 'sticky' | 'scroll';
    font: 'geist' | 'geist-mono' | 'geist-serif';
    density: 'comfortable' | 'compact';
}

const defaults: Appearance = {
    mode: 'system',
    preset: 'default',
    variant: 'sidebar',
    collapse: 'icon',
    width: 'centered',
    navbar: 'sticky',
    font: 'geist',
    density: 'comfortable',
};
const options: { [K in keyof Appearance]: readonly Appearance[K][] } = {
    mode: ['system', 'light', 'dark'],
    preset: THEME_PRESET_VALUES,
    variant: ['sidebar', 'inset', 'floating'],
    collapse: ['icon', 'offcanvas'],
    width: ['centered', 'full-width'],
    navbar: ['sticky', 'scroll'],
    font: ['geist', 'geist-mono', 'geist-serif'],
    density: ['comfortable', 'compact'],
};
const storageKey = 'rust-admin.appearance';

function readAppearance(serverTheme: string | undefined): Appearance {
    const appearance = { ...defaults };
    if (serverTheme === 'dark' || serverTheme === 'light' || serverTheme === 'system') appearance.mode = serverTheme;
    if (typeof window === 'undefined') return appearance;
    try {
        const saved: unknown = JSON.parse(window.localStorage.getItem(storageKey) ?? '{}');
        if (!saved || typeof saved !== 'object') return appearance;
        for (const key of Object.keys(appearance) as (keyof Appearance)[]) {
            const current = (saved as Record<string, unknown>)[key];
            if (typeof current === 'string' && (options[key] as readonly string[]).includes(current)) {
                Object.assign(appearance, { [key]: current });
            }
        }
    } catch {
        return appearance;
    }
    return appearance;
}

export function useAppearance(serverTheme?: string) {
    const [appearance, setAppearance] = useState<Appearance>(() => readAppearance(serverTheme));

    useEffect(() => {
        const prefersDark = window.matchMedia('(prefers-color-scheme: dark)');
        const apply = () => {
            const dark = appearance.mode === 'dark' || (appearance.mode === 'system' && prefersDark.matches);
            const root = document.documentElement;
            root.classList.toggle('dark', dark);
            root.dataset.themeMode = dark ? 'dark' : 'light';
            root.dataset.themePreset = appearance.preset;
            root.dataset.contentLayout = appearance.width;
            root.dataset.navbarStyle = appearance.navbar;
            root.dataset.font = appearance.font;
            root.dataset.density = appearance.density;
        };
        apply();
        prefersDark.addEventListener('change', apply);
        return () => prefersDark.removeEventListener('change', apply);
    }, [appearance]);

    function change<K extends keyof Appearance>(key: K, value: Appearance[K]) {
        const next = { ...appearance, [key]: value };
        setAppearance(next);
        try {
            window.localStorage.setItem(storageKey, JSON.stringify(next));
        } catch {
            // Preferences remain active in this page when browser storage is disabled.
        }
    }

    return { appearance, change };
}
