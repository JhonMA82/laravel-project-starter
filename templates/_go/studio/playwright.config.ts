import { randomBytes } from 'node:crypto';
import { mkdtempSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { defineConfig, devices } from '@playwright/test';

const port = Number(process.env.STARTER_E2E_PORT ?? 8765);
const testId = randomBytes(8).toString('hex');

process.env.STARTER_E2E_STATE ??= mkdtempSync(join(tmpdir(), 'rust-admin-e2e-'));
process.env.STARTER_E2E_ADMIN_EMAIL ??= `admin-${testId}@example.test`;
process.env.STARTER_E2E_ADMIN_PASSWORD ??= `App-e2e-${randomBytes(16).toString('hex')}`;

const executable = process.env.STARTER_PLAYWRIGHT_EXECUTABLE;
const python = process.env.STARTER_E2E_PYTHON || 'python';
const baseURL = `http://127.0.0.1:${port}`;

export default defineConfig({
    testDir: './tests/e2e',
    fullyParallel: false,
    workers: 1,
    forbidOnly: Boolean(process.env.CI),
    reporter: [['list'], ['html', { open: 'never' }]],
    expect: { timeout: 10_000 },
    timeout: 45_000,
    use: {
        baseURL,
        trace: 'retain-on-failure',
        screenshot: 'only-on-failure',
        launchOptions: executable ? { executablePath: executable } : {},
    },
    projects: [
        {
            name: 'desktop',
            use: { ...devices['Desktop Chrome'], viewport: { width: 1440, height: 900 } },
        },
        {
            name: 'tablet',
            testMatch: 'visual.spec.ts',
            use: {
                ...devices['Desktop Chrome'],
                viewport: { width: 820, height: 1180 },
                hasTouch: true,
            },
        },
        {
            name: 'mobile',
            testMatch: 'visual.spec.ts',
            use: { ...devices['Pixel 7'], defaultBrowserType: 'chromium' },
        },
    ],
    webServer: {
        command: `"${python}" tools/e2e_server.py`,
        url: `${baseURL}/up`,
        env: { STARTER_E2E_PORT: String(port) },
        reuseExistingServer: false,
        gracefulShutdown: { signal: 'SIGTERM', timeout: 10_000 },
        timeout: 60_000,
        stderr: 'pipe',
    },
});
