import { expect, test } from '@playwright/test';
import { mailLink, signIn, unique } from './helpers';

test('anonymous sessions are redirected to sign in', async ({ page }) => {
    await page.goto('/dashboard');
    await expect(page).toHaveURL(/\/login$/);
    await expect(page.getByRole('button', { name: /^(log|sign) in$/i })).toBeVisible();
});

test('a registered member verifies email and resets their password with the native mail broker', async ({
    page,
    browser,
}) => {
    const email = `member-${unique()}@example.test`;
    const password = `Member-initial-${unique()}`;
    const replacement = `Member-updated-${unique()}`;

    await page.goto('/register');
    await page.getByLabel(/^Name$/i).fill('Browser member');
    await page.getByLabel(/^Email$/i).fill(email);
    await page.getByLabel(/^Password$/i).fill(password);
    await page.getByLabel(/confirm password/i).fill(password);
    await page.getByRole('button', { name: /register|create account/i }).click();
    await expect(page).toHaveURL(/\/verify-email(\?|$)/);

    await page.goto(await mailLink('/verify-email/', email));
    await expect(page).toHaveURL(/\/(dashboard|organizations)(\?|$)/);
    const denied = await page.goto('/admin/users');
    expect(denied?.status()).toBe(403);

    const guest = await browser.newPage();
    try {
        await guest.goto('/forgot-password');
        await guest.getByLabel(/^Email$/i).fill(email);
        await guest.getByRole('button', { name: /send|reset/i }).click();
        await guest.goto(await mailLink('/reset-password/', email));
        await guest.getByLabel(/^Password$/i).fill(replacement);
        await guest.getByLabel(/confirm password/i).fill(replacement);
        await guest.getByRole('button', { name: /reset|change password/i }).click();
        await expect(guest).toHaveURL(/\/login/);
        await signIn(guest, email, replacement);
    } finally {
        await guest.close();
    }
});
