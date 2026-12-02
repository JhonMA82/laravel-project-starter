import { expect, test } from '@playwright/test';
import { mailLink, openScope, signIn, unique } from './helpers';

test('a platform role grants access and deactivation closes existing sessions', async ({ page, browser }) => {
    const name = `Operator ${unique()}`;
    const email = `${unique()}@example.test`;
    const role = `User reader ${unique()}`;
    const password = `Invited-operator-${unique()}`;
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

    const invited = await browser.newPage();
    try {
        await invited.goto(await mailLink('/reset-password/', email));
        await invited.getByLabel(/^Password$/i).fill(password);
        await invited.getByLabel(/confirm password/i).fill(password);
        await invited.getByRole('button', { name: /reset|change password/i }).click();
        await expect(invited).toHaveURL(/\/login/);
        await signIn(invited, email, password);
        if (invited.url().endsWith('/verify-email')) {
            await invited.getByRole('button', { name: /resend verification/i }).click();
            await invited.goto(await mailLink('/verify-email/', email));
        }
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
        await expect(invited).toHaveURL(/\/login/);
    } finally {
        await invited.close();
    }
});

test('external API credentials authorize only while active', async ({ page, request }) => {
    await signIn(page);
    await openScope(page);
    await page.goto('/settings/api-tokens');
    const label = `Documents reader ${unique()}`;
    await page.getByLabel('Label', { exact: true }).fill(label);
    await page.getByRole('button', { name: 'Issue credential' }).click();
    await expect(page.locator('pre')).toBeVisible();
    const credential = await page.locator('pre').innerText();
    expect((await request.get('/api/v1/documents')).status()).toBe(401);
    const headers = { authorization: `Bearer ${credential}` };
    expect((await request.get('/api/v1/documents', { headers })).status()).toBe(200);

    const row = page.getByRole('row').filter({ hasText: label });
    await row.getByRole('button', { name: 'Revoke' }).click();
    await page.getByRole('alertdialog').getByRole('button', { name: 'Confirm' }).click();
    await expect(row.getByText('Revoked')).toBeVisible();
    expect((await request.get('/api/v1/documents', { headers })).status()).toBe(401);
});
