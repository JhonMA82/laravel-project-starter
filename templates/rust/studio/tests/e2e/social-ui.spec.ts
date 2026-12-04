import { expect, test } from '@playwright/test';

test.skip(process.env.STARTER_SOCIAL_LOGIN !== 'true', 'Requires STARTER_SOCIAL_LOGIN=true');

test('enabled social login shows provider entry points', async ({ page }) => {
    await page.goto('/login');
    await expect(page.getByRole('link', { name: 'Github' })).toHaveAttribute('href', '/auth/github');
    await expect(page.getByRole('link', { name: 'Google' })).toHaveAttribute('href', '/auth/google');
    await expect(page.getByRole('link', { name: 'Microsoft' })).toHaveAttribute('href', '/auth/microsoft');
});
