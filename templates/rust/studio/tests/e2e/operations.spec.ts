import { Buffer } from 'node:buffer';
import { expect, test } from '@playwright/test';
import { createOrganization, openScope, options, signIn, unique } from './helpers';

const png = Buffer.from(
    'iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+aK3sAAAAASUVORK5CYII=',
    'base64',
);

test('authorized uploads are processed by a worker and private downloads require a session', async ({
    page,
    request,
}) => {
    await signIn(page);
    await openScope(page);
    await page.goto('/documents');
    await page.locator('input[type=file]').setInputFiles({ name: 'fixture.png', mimeType: 'image/png', buffer: png });
    await page.getByRole('button', { name: 'Upload document' }).click();
    await expect(page.getByText('fixture.png', { exact: true })).toBeVisible();
    await expect(async () => {
        await page.reload();
        await expect(page.getByRole('link', { name: 'Download' })).toBeVisible({ timeout: 1000 });
    }).toPass({ timeout: 15_000 });
    const url = await page.getByRole('link', { name: 'Download' }).getAttribute('href');
    expect(url).toMatch(/^\/documents\//);
    const response = await page.request.get(url!);
    expect(response.status()).toBe(200);
    expect(response.headers()['content-type']).toContain('image/png');
    expect(await response.body()).toEqual(png);
    expect((await request.get(url!, { maxRedirects: 0 })).status()).toBe(302);
    if (options.tenancy) {
        await createOrganization(page, `Other workspace ${unique()}`);
        expect((await page.request.get(url!, { maxRedirects: 0 })).status()).toBe(404);
    }
});

if (options.customers) {
    test('customer creation persists a notification and it can be marked as read', async ({ page }) => {
        await signIn(page);
        await openScope(page);
        await page.goto('/customers/create');
        await page.getByLabel(/^Name$/i).fill(`Notification fixture ${unique()}`);
        await page.getByLabel(/^Email$/i).fill(`${unique()}@example.test`);
        await page.getByLabel(/^Status$/i).selectOption('active');
        await page.getByRole('button', { name: /^Save$/i }).click();
        await expect(page).toHaveURL(/\/customers\/[0-9]+$/);
        await page.goto('/notifications');
        const notice = page.getByRole('listitem').filter({ hasText: 'Customer created' }).first();
        await expect(notice).toBeVisible();
        await notice.getByRole('button', { name: 'Mark as read' }).click();
        await expect(notice.getByRole('button', { name: 'Mark as read' })).toHaveCount(0);
    });
}

if (options.customers && options.tenancy) {
    test('a tenant cannot read another tenant customer by direct id', async ({ page }) => {
        await signIn(page);
        await openScope(page);
        await page.goto('/customers/create');
        await page.getByLabel(/^Name$/i).fill(`Isolation ${unique()}`);
        await page.getByLabel(/^Email$/i).fill(`${unique()}@example.test`);
        await page.getByLabel(/^Status$/i).selectOption('active');
        await page.getByRole('button', { name: /^Save$/i }).click();
        await expect(page).toHaveURL(/\/customers\/[0-9]+$/);
        const url = new URL(page.url());
        await createOrganization(page, `Isolated workspace ${unique()}`);
        expect((await page.request.get(url.pathname, { maxRedirects: 0 })).status()).toBe(404);
    });
}

if (options.profile === 'enterprise') {
    test('a queued workflow waits for a decision and asynchronous export writes a CSV', async ({ page }) => {
        await signIn(page);
        await openScope(page);
        await page.goto('/enterprise');
        const title = `Approval ${unique()}`;
        await page.getByLabel('Approval title').fill(title);
        await page.getByRole('button', { name: 'Request approval' }).click();
        const record = page.getByRole('row').filter({ hasText: title });
        await expect(record).toBeVisible();
        await expect(async () => {
            await page.reload();
            await expect(record.getByRole('button', { name: 'Approve', exact: true })).toBeVisible({ timeout: 1000 });
        }).toPass({ timeout: 15_000 });
        await record.getByRole('button', { name: 'Approve', exact: true }).click();
        await expect(async () => {
            await page.reload();
            await expect(record.getByText('approved', { exact: true })).toBeVisible({ timeout: 1000 });
        }).toPass({ timeout: 15_000 });

        await page.getByRole('button', { name: 'Export documents' }).click();
        const csv = page.getByRole('link', { name: 'Download CSV' }).first();
        await expect(async () => {
            await page.reload();
            await expect(csv).toBeVisible({ timeout: 1000 });
        }).toPass({ timeout: 15_000 });
        const url = await csv.getAttribute('href');
        expect(url).toMatch(/^\/enterprise\/exports\//);
        const response = await page.request.get(url!);
        expect(response.status()).toBe(200);
        expect(response.headers()['content-type']).toContain('text/csv');
    });
}
