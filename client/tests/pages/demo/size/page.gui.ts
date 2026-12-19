import { test } from '../../../fixtures';

test.describe('demo - size', () => {
  test('can simple load', async ({ page }) => {
    await page.goto('http://localhost:4173/demo/size/');
    await page.waitForLoadState('networkidle');
  });
});
