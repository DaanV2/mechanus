import { test } from '../fixtures';

test.describe('main page', () => {
  test('can simple load', async ({ page }) => {
    await page.goto('http://localhost:4173/');
    await page.waitForLoadState('networkidle');
  });
});
