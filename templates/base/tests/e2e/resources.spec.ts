import { existsSync } from 'node:fs';
import { expect, test, type Page } from '@playwright/test';
import { activateOrganization, createOrganization, openScope, options, signIn, unique } from './helpers';

async function createResource(page: Page, path: string, name: string) {
    await page.goto(`${path}/create`);
    await page.getByLabel(/^Name$/i).fill(name);
    await page.getByLabel(/^Email$/i).fill(`${unique()}@example.test`);
    await page.getByLabel(/^Status$/i).selectOption('active');
    await page.getByRole('button', { name: /^Save$/i }).click();
    await expect(page).toHaveURL(new RegExp(`${path}/[0-9]+$`));
    return new URL(page.url()).pathname;
}

if (options.customers) {
    test('customers can be created, searched, updated, audited and deleted', async ({ page }) => {
        await signIn(page);
        await openScope(page);
        const name = `Atlantis ${unique()}`;
        const path = await createResource(page, '/customers', name);

        await page.goto('/customers?q=Atlantis');
        await expect(page.getByRole('row', { name: new RegExp(name) })).toBeVisible();
        await page.goto('/customers?q=UnmatchedFixture');
        await expect(page.getByRole('row', { name: new RegExp(name) })).toHaveCount(0);

        await page.goto(`${path}/edit`);
        await page.getByLabel(/^Name$/i).fill(`${name} updated`);
        await page.getByRole('button', { name: /^Save$/i }).click();
        await expect(page.getByText(`${name} updated`, { exact: true }).first()).toBeVisible();

        await page.goto('/audit');
        await expect(page.getByText(/customers?/i).first()).toBeVisible();

        await page.goto(path);
        await page.getByRole('button', { name: /^Delete$/i }).click();
        const dialog = page.getByRole('alertdialog').or(page.getByRole('dialog'));
        await dialog.getByRole('button', { name: /^Delete$|^Confirm$/i }).click();
        await expect(page).toHaveURL(/\/customers$/);
        await expect(page.getByRole('row', { name: new RegExp(name) })).toHaveCount(0);
    });
}

if (options.tenancy && options.customers) {
    test('switching workspace isolates customer lists and detail views', async ({ page }) => {
        await signIn(page);
        const org = `North ${unique()}`;
        await createOrganization(page, org);
        const customer = `North account ${unique()}`;
        const path = await createResource(page, '/customers', customer);

        await createOrganization(page, `South ${unique()}`);
        await page.goto('/customers');
        await expect(page.getByRole('row', { name: new RegExp(customer) })).toHaveCount(0);
        const denied = await page.goto(path);
        expect(denied?.status()).toBe(404);

        await activateOrganization(page, org);
        await page.goto('/customers');
        await expect(page.getByRole('row', { name: new RegExp(customer) })).toBeVisible();
    });
}

if (existsSync('src/starter/generated/procurement/supplier.rs')) {
    test('a newly generated resource is usable from the standalone app', async ({ page }) => {
        await signIn(page);
        await openScope(page);
        const supplier = `Supplier ${unique()}`;
        const path = await createResource(page, '/procurement/suppliers', supplier);
        await page.goto(path);
        await expect(page.getByText(supplier, { exact: true }).first()).toBeVisible();
    });
}
