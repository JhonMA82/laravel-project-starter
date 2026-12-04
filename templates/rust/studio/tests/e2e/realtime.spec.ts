import { expect, test } from '@playwright/test';
import { openScope, options, signIn, unique } from './helpers';

test.skip(process.env.STARTER_E2E_BROADCAST !== 'reverb', 'Requires STARTER_E2E_BROADCAST=reverb');
test.skip(!options.customers, 'Requires the customers profile');

test('a customer notification reaches the inbox without a reload', async ({ page }) => {
    await signIn(page);
    await openScope(page);
    await page.goto('/notifications');
    await expect(page.getByText('No notifications')).toBeVisible();

    const other = await page.context().newPage();
    await other.goto('/customers/create');
    await other.getByLabel(/^Name$/i).fill(`Realtime fixture ${unique()}`);
    await other.getByLabel(/^Email$/i).fill(`${unique()}@example.test`);
    await other.getByLabel(/^Status$/i).selectOption('active');
    await other.getByRole('button', { name: /^Save$/i }).click();
    await expect(other).toHaveURL(/\/customers\/[0-9]+$/);

    await expect(page.getByRole('listitem').filter({ hasText: 'Customer created' }).first()).toBeVisible({
        timeout: 20_000,
    });
    await other.close();
});
