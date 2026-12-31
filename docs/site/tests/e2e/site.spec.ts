import { expect, test } from '@playwright/test';

test('the home page links every section', async ({ page }) => {
  await page.goto('./');
  for (const name of ['Get started', 'Guides', 'Tools', 'Reference', 'Concepts', 'Developer']) {
    await expect(page.getByRole('heading', { name })).toBeVisible();
  }
});

test('a page renders with its navigation and rewritten links', async ({ page }) => {
  await page.goto('get-started/docker/');
  await expect(page.getByRole('heading', { name: 'Run the Docker image', level: 1 })).toBeVisible();
  await expect(page.getByRole('link', { name: 'Docker', exact: true })).toHaveAttribute(
    'aria-current',
    'page'
  );

  await page.getByRole('link', { name: 'run the app directly', exact: false }).first().click();
  await expect(page).toHaveURL(/\/get-started\/run-directly\//);
});

test('search finds a page by what is written in it', async ({ page }) => {
  await page.goto('./');
  await page.locator('html[data-hydrated]').waitFor({ state: 'attached' });

  // "multi-arch" only appears in the body of the Docker page, not in any title or the navigation.
  await page.getByRole('searchbox', { name: 'Search the documentation' }).fill('multi-arch');
  await expect(page.getByRole('main').getByText(/not available|No results/)).toHaveCount(0);
  await expect(page.locator('header a[href$="/get-started/docker/"]').first()).toBeVisible();
});

test('an unknown path gets the 404 page with a 404 status', async ({ page }) => {
  const response = await page.goto('nothing-here/');

  expect(response?.status()).toBe(404);
  await expect(page.getByText('Not Found')).toBeVisible();
});

test('a path from before the sections redirects to the page', async ({ page }) => {
  await page.goto('configuration/battle-maps/');
  await expect(page).toHaveURL(/\/guides\/battle-maps\//);
});

test('a renamed page redirects from its old address', async ({ page }) => {
  await page.goto('get-started/binaries/');
  await expect(page).toHaveURL(/\/get-started\/run-directly\//);

  await page.goto('guides/config-builder/');
  await expect(page).toHaveURL(/\/tools\/config-builder\//);
});

test('schema.json is published and valid', async ({ request }) => {
  const response = await request.get('schema.json');
  expect(response.ok()).toBeTruthy();

  const schema = await response.json();
  expect(schema.$schema).toContain('json-schema.org');
  expect(schema.properties.server.properties.port.type).toBe('integer');
});

test('diagrams are drawn, also after navigating and switching theme', async ({ page }) => {
  const drawn = page.locator('article pre.mermaid > svg');
  const failed = page.getByText('Syntax error in text');

  await page.goto('concepts/scenes/');
  await expect(drawn).toHaveCount(2);

  await page
    .getByRole('navigation', { name: 'Documentation' })
    .getByRole('link', { name: 'Authentication', exact: true })
    .click();
  await expect(page).toHaveURL(/\/authentication\//);
  await expect(drawn).toHaveCount(2);
  await expect(drawn.first()).toContainText('LoginService.Login');

  const before = await drawn.first().innerHTML();
  await page.getByRole('button', { name: /Switch to (light|dark) theme/ }).click();
  await expect.poll(() => drawn.first().innerHTML()).not.toBe(before);
  await expect(drawn).toHaveCount(2);
  await expect(failed).toHaveCount(0);
});
