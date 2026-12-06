import { defineConfig } from '@playwright/test';

// CI builds with BASE_PATH=/<repo>, as Pages serves the site; scripts/serve.mjs does the same.
const base = (process.env.BASE_PATH ?? '').replace(/\/$/, '');

// Runs against the built site (`npm run build` first), served the way Pages serves it.
export default defineConfig({
  testDir: 'tests/e2e',
  fullyParallel: true,
  reporter: process.env.CI ? 'github' : 'list',
  use: {
    // Ends in a slash so the tests' relative paths land under the base path.
    baseURL: `http://localhost:4173${base}/`,
    // Point at an installed browser to skip `npx playwright install`.
    launchOptions: { executablePath: process.env.PLAYWRIGHT_BROWSER_PATH || undefined }
  },
  webServer: {
    command: 'npm run preview -- 4173',
    url: `http://localhost:4173${base}/`,
    reuseExistingServer: !process.env.CI
  }
});
