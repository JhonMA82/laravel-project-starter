import { randomBytes } from 'node:crypto';
import { existsSync, readdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import { expect, type Page } from '@playwright/test';

export const unique = () => randomBytes(6).toString('hex');

type StarterOptions = {
    profile: 'admin' | 'saas' | 'enterprise';
    tenancy: boolean;
    customers: boolean;
};

export const options: StarterOptions = existsSync('starter.json')
    ? (JSON.parse(readFileSync('starter.json', 'utf-8')) as StarterOptions)
    : { profile: 'enterprise', tenancy: true, customers: true };

export async function signIn(
    page: Page,
    email = process.env.STARTER_E2E_ADMIN_EMAIL ?? '',
    password = process.env.STARTER_E2E_ADMIN_PASSWORD ?? '',
) {
    await page.goto('/login');
    await page.getByLabel(/^Email$/i).fill(email);
    await page.getByLabel(/^Password$/i).fill(password);
    await page.getByRole('button', { name: /^(log|sign) in$/i }).click();
    await expect(page).toHaveURL(/\/(dashboard|verify-email|organizations)(\?|$)/);
}

export async function createOrganization(page: Page, name: string) {
    await page.goto('/organizations');
    await page.getByLabel(/organization name/i).fill(name);
    await page.getByRole('button', { name: /create organization/i }).click();
    await expect(page).toHaveURL(/\/organizations\/\d+\/settings/);
}

export async function activateOrganization(page: Page, name: string) {
    await page.goto('/organizations');
    await page.getByRole('button', { name: `Switch to ${name}`, exact: true }).click();
    await expect(page.getByText(name, { exact: true }).first()).toBeVisible();
}

export async function openScope(page: Page) {
    if (options.tenancy) {
        await createOrganization(page, `E2E ${unique()}`);
    }
}

export async function mailLink(prefix: string, recipient: string): Promise<string> {
    const state = process.env.STARTER_E2E_STATE ?? '';
    let link = '';
    await expect
        .poll(
            () => {
                const mailbox = join(state, 'mailbox');
                if (!existsSync(mailbox)) return false;
                for (const file of readdirSync(mailbox)) {
                    if (!file.endsWith('.json')) continue;
                    const message = JSON.parse(readFileSync(join(mailbox, file), 'utf8')) as {
                        recipients: string[];
                        html: string | null;
                        text: string | null;
                    };
                    if (!message.recipients.includes(recipient)) continue;
                    const content = message.html ?? message.text ?? '';
                    for (const [raw] of content.matchAll(/https?:\/\/[^\s"'<>]+/g)) {
                        const url = new URL(raw.replaceAll('&amp;', '&').replace(/[).,;]+$/, ''));
                        if (url.pathname.startsWith(prefix)) {
                            link = url.pathname + url.search;
                            return true;
                        }
                    }
                }
                return false;
            },
            { timeout: 20_000, message: `mail for ${prefix} was not captured` },
        )
        .toBe(true);
    return link;
}
