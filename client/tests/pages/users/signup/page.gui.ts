import { test } from '../../../fixtures';

test.describe('users - signup', () => {
  test('can simple load', async ({ page }) => {
    await page.goto('http://localhost:4173/users/signup/');
    await page.waitForLoadState('networkidle');
  });
});
