import { readdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';
import { expect, test } from '@playwright/test';

test.skip(process.env.STARTER_EMAIL_OTP !== 'true', 'Requires STARTER_EMAIL_OTP=true');

test('a password login requires the emailed one-time code', async ({ page }) => {
    await page.goto('/login');
    await page.getByLabel(/^Email$/i).fill(process.env.STARTER_E2E_ADMIN_EMAIL ?? '');
    await page.getByLabel(/^Password$/i).fill(process.env.STARTER_E2E_ADMIN_PASSWORD ?? '');
    await page.getByRole('button', { name: /^(log|sign) in$/i }).click();
    await expect(page).toHaveURL(/\/two-factor$/);

    await page.getByLabel('Verification code').fill('999999');
    await page.getByRole('button', { name: 'Verify code' }).click();
    await expect(page.getByText('The code is invalid or expired.')).toBeVisible();

    let code = '';
    await expect
        .poll(
            () => {
                const mailbox = join(process.env.STARTER_E2E_STATE ?? '', 'mailbox');
                for (const file of readdirSync(mailbox)) {
                    if (!file.endsWith('.json')) continue;
                    const message = JSON.parse(readFileSync(join(mailbox, file), 'utf8')) as {
                        text: string | null;
                    };
                    const match = message.text?.match(/\b(\d{6})\b/);
                    if (match) code = match[1];
                }
                return code.length;
            },
            { timeout: 20_000 },
        )
        .toBe(6);

    await page.getByLabel('Verification code').fill(code);
    await page.getByRole('button', { name: 'Verify code' }).click();
    await expect(page).toHaveURL(/\/dashboard$/);
});
