import { expect, test } from "../../../../lib/fixtures";
import { User } from "../../../../lib/users/create";
import { submitLogin } from "../../../../lib/users/login";

test.describe("admin account", { tag: ["@users", "@admin"] }, () => {
  test("can login as the admin using the default initialize credentials", async ({
    page,
  }) => {
    const user = User.createAdmin();

    await test.step("by loggin in", async () => {
      await page.goto("/users/login/");
      await submitLogin(page, user);
    });

    await test.step("by awaiting until we are on await page.getByRole('button', { name: 'Sign in' }).click();the user profile page", async () => {
      await page.waitForLoadState("networkidle");
      await page.waitForURL(/\/users\/profile\//);
      const cookie = await page.evaluate(() => {
        return document.cookie;
      });
      expect(cookie).toContain("access-token=");

      await expect(page).toHaveTitle("User - " + user.name);
    });
  });
});
