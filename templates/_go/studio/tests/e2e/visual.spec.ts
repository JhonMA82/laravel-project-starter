import { expect, test } from '@playwright/test';
import { signIn } from './helpers';

test('dashboard renders within the viewport and supports theme and keyboard interaction', async ({ page }, info) => {
    await page.emulateMedia({ colorScheme: 'light', reducedMotion: 'reduce' });
    await signIn(page);
    await page.goto('/dashboard');
    await expect(page.getByRole('heading', { name: /^Dashboard$/i })).toBeVisible();
    const html = page.locator('html');
    const navigation = page.getByRole('button', { name: /toggle theme/i });
    await expect(navigation).toBeVisible();

    const fitsViewport = () => document.documentElement.scrollWidth <= window.innerWidth + 1;
    await expect.poll(() => page.evaluate(fitsViewport)).toBe(true);

    await page.keyboard.press('Tab');
    expect(await page.evaluate(() => document.activeElement !== document.body)).toBe(true);
    await expect(html).not.toHaveClass(/\bdark\b/);
    await page.screenshot({ path: info.outputPath('dashboard-light.png'), fullPage: true });
    await navigation.focus();
    await page.keyboard.press('Enter');
    await expect(html).toHaveClass(/\bdark\b/);
    await page.screenshot({ path: info.outputPath('dashboard-dark.png'), fullPage: true });
    await expect.poll(() => page.evaluate(fitsViewport)).toBe(true);
    await navigation.focus();
    await page.keyboard.press('Enter');
    await expect(html).not.toHaveClass(/\bdark\b/);
});
