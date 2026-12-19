import { expect, test } from "@playwright/test";
import { User } from "../../lib/users/create";
import { login } from "../../lib/users/login";

test.describe("login state of a logged in user", { tag: ["@users"] }, () => {
  test("the nav bar never offers to log in", async ({ page }) => {
    await login(page, User.createAdmin());

    await test.step("on the prerendered page, before the client has started", async () => {
      await page.route("**/_app/**/*.js", (route) => route.abort());
      await page.goto("/users/invites/");

      await expect(page.getByRole("navigation").getByRole("link", { name: "Home" })).toBeAttached();
      await expect(page.getByRole("navigation").getByRole("link", { name: "Login" })).toHaveCount(0);
    });
  });

  test("an admin page stays open when only the refresh token is left", async ({ page, context }) => {
    await login(page, User.createAdmin());

    // Leave the app, so no request of the profile page brings the token back
    await page.goto("about:blank");
    // What the browser does with the access token once it expired
    await context.clearCookies({ name: "access-token" });
    // The button is prerendered, only the request for the list shows that the page decided to stay
    const listed = page.waitForResponse(/InviteService\/List/);
    await page.goto("/users/invites/");
    await listed;

    await expect(page.getByRole("navigation").getByRole("link", { name: "Login" })).toHaveCount(0);
    await expect(page).toHaveURL(/\/users\/invites\//);
  });
});
