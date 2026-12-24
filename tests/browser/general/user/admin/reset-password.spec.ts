import { expect, test } from "../../../../lib/fixtures";
import { User } from "../../../../lib/users/create";
import { login, signup, submitLogin } from "../../../../lib/users/login";

test.describe("admin users list", { tag: ["@users", "@admin"] }, () => {
  test("admin can reset the password of a user", async ({ page, context }) => {
    const admin = User.createAdmin();
    const user = User.createRandom();
    const newPassword = "reset-" + crypto.randomUUID();

    await test.step("by creating a new user", async () => {
      await signup(page, user);
      await context.clearCookies();
    });

    await test.step("by logging in as the admin", async () => {
      await login(page, admin);
    });

    await test.step("by resetting the password from the users list", async () => {
      await page.goto("/users/");
      await expect(page).toHaveTitle("Users");

      const row = page.getByRole("row").filter({ hasText: user.name });
      await row
        .getByRole("button", { name: `Reset password of ${user.name}` })
        .click();

      const dialog = page.getByRole("dialog");
      await dialog.getByLabel("New password", { exact: true }).fill(newPassword);
      await dialog.getByLabel("Confirm new password").fill(newPassword);
      await dialog.getByRole("button", { name: "Reset" }).click();

      await expect(page.getByRole("status")).toHaveText(
        `Password of ${user.name} has been reset`,
      );
      await context.clearCookies();
    });

    await test.step("by failing to login with the old password", async () => {
      await page.goto("/users/login/");
      await submitLogin(page, user);
      await expect(page.getByText("wrong password / username")).toBeVisible();
    });

    await test.step("by logging in with the new password", async () => {
      await login(page, { name: user.name, password: newPassword });
      await expect(page).toHaveTitle("User - " + user.name);
    });
  });

  test("non admin users are redirected away from the users list", async ({
    page,
  }) => {
    await signup(page, User.createRandom());
    await page.goto("/users/");
    await page.waitForURL(/\/users\/profile\//);
  });
});
