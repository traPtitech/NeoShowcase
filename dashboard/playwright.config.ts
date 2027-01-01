import { defineConfig, devices } from '@playwright/test'

/**
 * End-to-end tests (e2e/README.md). They run against the production build of the dashboard, which `pnpm test:e2e` builds
 * first, and the actual backend, which is built by the global setup. No web server is configured here, as every test
 * starts its own (e2e/support/test.ts).
 */
export default defineConfig({
  testDir: 'e2e',
  globalSetup: './e2e/support/build.ts',
  outputDir: 'test-results',
  fullyParallel: true,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 1 : 0,
  workers: process.env.CI ? undefined : 4,
  reporter: [[process.env.CI ? 'github' : 'list'], ['html', { open: 'never' }], ['./e2e/support/rpcCoverage.ts']],
  use: {
    locale: 'ja-JP',
    timezoneId: 'Asia/Tokyo',
    trace: 'retain-on-failure',
    screenshot: 'only-on-failure',
  },
  projects: [
    { name: 'desktop', use: devices['Desktop Chrome'], testIgnore: '**/mobile.spec.ts' },
    { name: 'mobile', use: devices['Pixel 7'], testMatch: '**/mobile.spec.ts' },
  ],
})
