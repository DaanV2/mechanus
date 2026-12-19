import { test } from '../../fixtures';

test.describe('demo', () => {
  test('can simple load', async ({ page }) => {
    await page.goto('http://localhost:4173/demo/');
    await page.waitForLoadState('networkidle');
  });
});
