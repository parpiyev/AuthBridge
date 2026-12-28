import { defineConfig, devices } from '@playwright/test';

const APP_URL = 'http://localhost:5273';

// Files are named *.e2e.ts, so that Vitest does not pick them up.
export default defineConfig({
  testDir: './e2e',
  testMatch: '**/*.e2e.ts',
  fullyParallel: true,
  forbidOnly: Boolean(process.env.CI),
  retries: 0,
  workers: 4,
  reporter: 'list',
  use: {
    baseURL: APP_URL,
    // The Chrome installed on the machine: no browser is downloaded.
    channel: 'chrome',
    locale: 'uz-UZ',
    trace: 'retain-on-failure',
  },
  projects: [
    {
      name: 'mobile',
      use: { viewport: { width: 375, height: 812 }, hasTouch: true, isMobile: true },
    },
    {
      name: 'desktop',
      use: { ...devices['Desktop Chrome'], viewport: { width: 1280, height: 800 } },
    },
  ],
  webServer: {
    command: './e2e/start-stack.sh',
    // Goes through Vite to the API and its database: all of them are up.
    url: `${APP_URL}/api/health`,
    timeout: 120_000,
    reuseExistingServer: false,
    gracefulShutdown: { signal: 'SIGTERM', timeout: 10_000 },
  },
});
