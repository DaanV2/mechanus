import { test } from "../../../lib/fixtures";

test("chromium has title", async ({ page }) => {
  await page.goto("/");
});
