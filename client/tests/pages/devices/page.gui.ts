import { test } from '../../fixtures';

test.describe('devices', () => {
  test('can simple load', async ({ page }) => {
    await page.goto('http://localhost:4173/devices/');
    await page.waitForLoadState('networkidle');
  });
});
