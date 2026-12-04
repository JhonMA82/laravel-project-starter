import { expect, test } from '@playwright/test';
import { signIn } from './helpers';

test('locale changes the shell without leaving the current page', async ({ page }) => {
    await signIn(page);
    await page.goto('/dashboard');
    await page.getByRole('button', { name: 'Locale' }).click();
    await page.getByRole('menuitem', { name: 'Español', exact: true }).click();
    await expect(page).toHaveURL(/\/dashboard/);
    await expect(page.getByRole('link', { name: 'Panel', exact: true }).first()).toBeVisible();
    await page.getByRole('button', { name: 'Idioma' }).click();
    await page.getByRole('menuitem', { name: 'English', exact: true }).click();
    await expect(page.getByRole('link', { name: 'Dashboard', exact: true }).first()).toBeVisible();
});
