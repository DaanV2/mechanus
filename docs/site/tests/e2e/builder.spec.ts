import { readFile } from 'node:fs/promises';
import { parse } from 'yaml';
import { expect, test, type Page } from '@playwright/test';

// The page is prerendered, so input typed before it hydrates would be lost.
async function openBuilder(page: Page) {
  await page.goto('guides/config-builder/');
  await page.locator('html[data-hydrated]').waitFor({ state: 'attached' });
}

test('changing a setting updates the preview, and only what changed is written', async ({
  page
}) => {
  await openBuilder(page);
  const preview = page.getByLabel('config.yaml preview');

  await expect(preview).toContainText('Everything is at its default');
  await expect(preview).toContainText('yaml-language-server: $schema=');

  await page.getByLabel('server.port', { exact: true }).fill('9000');
  await expect(preview).toContainText('port: 9000');
  await expect(preview).not.toContainText('static');

  // Back to the default: nothing to write again.
  await page.getByLabel('server.port', { exact: true }).fill('8080');
  await expect(preview).toContainText('Everything is at its default');
});

test('the download is a valid config.yaml', async ({ page }) => {
  await openBuilder(page);
  await page.getByLabel('server.port', { exact: true }).fill('9100');
  await page.getByLabel('server.host', { exact: true }).fill('0.0.0.0');

  const download = page.waitForEvent('download');
  await page.getByRole('button', { name: 'Download' }).click();
  const file = await download;

  expect(file.suggestedFilename()).toBe('config.yaml');
  const text = await readFile((await file.path()) as string, 'utf8');
  expect(parse(text)).toEqual({ server: { port: 9100, host: '0.0.0.0' } });
});

test('a bad duration is flagged', async ({ page }) => {
  await openBuilder(page);
  await page.getByPlaceholder('Filter settings').fill('access-token-duration');
  await page.getByLabel('auth.access-token-duration').fill('soon');

  await expect(page.getByText('Not a duration')).toBeVisible();
});

test('the settings reference lists a setting with its flag and environment variable', async ({
  page
}) => {
  await page.goto('reference/settings/');
  const row = page.locator('tr[id="server.port"]');

  await expect(row).toContainText('8080');
  await expect(row).toContainText('--server.port');
  await expect(row).toContainText('SERVER_PORT');
});
