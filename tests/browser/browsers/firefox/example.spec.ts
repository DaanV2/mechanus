import { test, expect } from "../../../lib/fixtures";

test("firefox has title", async ({ page }) => {
  await page.goto("/");

  // Expect a title "to contain" a substring.
  await expect(page).toHaveTitle(/Mechanus/);
});
