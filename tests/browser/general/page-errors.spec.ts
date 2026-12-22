import { test } from "../../lib/fixtures";

// These only pass when the fixture fails them
test.describe("page errors", () => {
  test.fail("an uncaught error fails the test", async ({ page }) => {
    await page.setContent('<script>throw new Error("boom")</script>');
  });

  test.fail("a logged error fails the test, also in a context of its own", async ({ browser }) => {
    const context = await browser.newContext();
    const page = await context.newPage();
    await page.setContent('<script>console.error("boom")</script>');
    await context.close();
  });
});
