import { expect, test } from '@playwright/test';
import { createOrganization, signIn, unique } from './helpers';

test('supplier workspace composes contacts, documents and a domain action', async ({ page }) => {
    await signIn(page);
    await createOrganization(page, `Procurement ${unique()}`);

    const supplier = `Supplier ${unique()}`;
    await page.goto('/procurement/suppliers/create');
    await page.getByLabel(/^Name$/i).fill(supplier);
    await page.getByLabel(/^Email$/i).fill(`${unique()}@example.test`);
    await page.getByLabel(/^Status$/i).selectOption('active');
    await page.getByRole('button', { name: /^Save$/i }).click();
    await expect(page).toHaveURL(/\/procurement\/suppliers\/[0-9]+$/);

    await page.getByRole('link', { name: 'Workspace', exact: true }).click();
    await expect(page.getByText('Supplier details', { exact: true })).toBeVisible();

    const contact = `Contact ${unique()}`;
    await page.getByLabel('Name', { exact: true }).fill(contact);
    await page.getByLabel('Email', { exact: true }).fill(`${unique()}@example.test`);
    await page.getByLabel('Role', { exact: true }).fill('Buyer');
    await page.getByRole('button', { name: 'Add contact' }).click();
    await expect(page.getByRole('cell', { name: contact })).toBeVisible();

    await page.locator('input[type=file]').setInputFiles({
        name: 'supplier.pdf',
        mimeType: 'application/pdf',
        buffer: Buffer.from('%PDF-1.4\nsupplier fixture\n'),
    });
    await page.getByRole('button', { name: 'Upload document' }).click();
    await expect(async () => {
        await page.reload();
        await expect(page.getByRole('link', { name: 'Download' })).toBeVisible({ timeout: 1000 });
    }).toPass({ timeout: 20_000 });

    await page.getByRole('button', { name: 'Suspend supplier' }).click();
    await page.getByRole('alertdialog').getByRole('button', { name: 'Confirm' }).click();
    await expect(page.getByText('suspended', { exact: true })).toBeVisible();
});
