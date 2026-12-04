import { expect, test } from '@playwright/test';
import { signIn, unique } from './helpers';

test('a platform role grants access and deactivation closes existing sessions', async ({ page, browser }) => {
    const name = `Operator ${unique()}`;
    const email = `${unique()}@example.test`;
    const role = `User reader ${unique()}`;
    await signIn(page);
    await page.goto('/admin/roles');
    await page.getByRole('button', { name: 'Create role', exact: true }).click();
    await page.getByLabel('Role name').fill(role);
    await page.getByLabel('Permissions', { exact: true }).fill('users.read');
    await page
        .locator('form')
        .filter({ has: page.getByLabel('Role name') })
        .getByRole('button', { name: 'Create role' })
        .click();
    await expect(page.getByRole('row').filter({ hasText: role })).toBeVisible();

    await page.goto('/admin/users');
    await page.getByRole('button', { name: 'Invite user', exact: true }).click();
    await page.getByLabel(/^Name$/i).fill(name);
    await page.getByLabel(/^Email$/i).fill(email);
    await page.getByRole('button', { name: 'Send invitation' }).click();
    await expect(page.getByRole('row').filter({ hasText: name })).toBeVisible();
    const flash = await page.getByRole('status').innerText();
    const temporary = /Temporary password:\s*(\S+)/.exec(flash)?.[1];
    expect(temporary).toBeTruthy();

    const invited = await browser.newPage();
    try {
        await signIn(invited, email, temporary);
        expect((await invited.goto('/admin/users'))?.status()).toBe(403);

        await page.getByRole('button', { name: `Assign roles to ${name}` }).click();
        await page.getByRole('checkbox', { name: role, exact: true }).check();
        await page.getByRole('button', { name: 'Save roles' }).click();
        await expect(page.getByText('Roles updated.', { exact: true })).toBeVisible();
        expect((await invited.goto('/admin/users'))?.status()).toBe(200);

        await page.getByRole('button', { name: `Edit ${name}` }).click();
        await page.getByRole('checkbox', { name: 'Active account' }).uncheck();
        await page.getByRole('button', { name: 'Save user' }).click();
        await expect(page.getByRole('row').filter({ hasText: name }).getByText('Inactive')).toBeVisible();
        await invited.goto('/admin/users');
        await expect(invited).toHaveURL(/\/login$/);
    } finally {
        await invited.close();
    }
});

test('API token credentials can be issued and revoked from the UI', async ({ page }) => {
    await signIn(page);
    await page.goto('/settings/api-tokens');
    const label = `Documents reader ${unique()}`;
    await page.getByLabel('Label', { exact: true }).fill(label);
    await page.getByRole('button', { name: 'Issue credential' }).click();
    await expect(page.locator('pre')).toBeVisible();
    expect((await page.locator('pre').innerText()).length).toBeGreaterThan(20);

    const row = page.getByRole('row').filter({ hasText: label });
    await row.getByRole('button', { name: 'Revoke' }).click();
    await page.getByRole('alertdialog').getByRole('button', { name: 'Confirm' }).click();
    await expect(row.getByText('Revoked')).toBeVisible();
});
