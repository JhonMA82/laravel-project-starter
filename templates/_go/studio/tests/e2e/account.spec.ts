import { expect, test } from '@playwright/test';
test('anonymous sessions are redirected to sign in', async ({ page }) => {
    await page.goto('/dashboard');
    await expect(page).toHaveURL(/\/login$/);
    await expect(page.getByRole('button', { name: /^(log|sign) in$/i })).toBeVisible();
});
