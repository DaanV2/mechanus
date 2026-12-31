import { expect, test } from "../../../lib/fixtures";
import { User } from "../../../lib/users/create";
import { login } from "../../../lib/users/login";

// Chromium only: the integrations are one setting of the whole server, so two browsers would change each other's
test.describe("integrations", { tag: ["@scenes"] }, () => {
  test("an admin saves and removes a Hue bridge", async ({ page }) => {
    await login(page, User.createAdmin());
    await page.goto("/integrations/");
    const hue = page.getByRole("region", { name: "Philips Hue" });

    await test.step("by typing its key", async () => {
      await hue.getByRole("radio", { name: "I have an application key" }).check();
      // Nothing listens there
      await hue.getByLabel("Bridge address").fill("127.0.0.1:1");
      await hue.getByLabel("Application key", { exact: true }).fill("browser-test-key");
      await hue.getByRole("button", { name: "Save" }).click();
      await expect(hue.getByRole("status")).toHaveText("Saved.");
      await expect(hue).toContainText("Bridge 127.0.0.1:1, application key set");
    });

    await test.step("which is not shown again", async () => {
      await page.reload();
      await expect(hue).toContainText("application key set");
      expect(await page.content()).not.toContain("browser-test-key");
    });

    await test.step("and removing it", async () => {
      await hue.getByRole("button", { name: "Remove" }).click();
      await expect(hue).toContainText("Not set up");
    });
  });
});
