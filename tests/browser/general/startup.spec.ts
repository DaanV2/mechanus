import { type Page } from "@playwright/test";
import { expect, test } from "../../lib/fixtures";
import { User } from "../../lib/users/create";
import { login, signup } from "../../lib/users/login";

/** Holds back the client's scripts, like a slow machine or network does, until the returned function is called */
async function holdScripts(page: Page): Promise<() => void> {
  const gate = Promise.withResolvers<void>();
  await page.route(/\/_app\/.*\.js$/, async (route) => {
    await gate.promise;
    await route.continue();
  });

  return gate.resolve;
}

test.describe("before the client has started", { tag: ["@users"] }, () => {
  test("the controls of a page can't be used", async ({ page }) => {
    await login(page, User.createAdmin());
    const release = await holdScripts(page);
    await page.goto("/users/invites/", { waitUntil: "commit" });
    const create = page.getByRole("button", { name: "Create invite" });

    // Submitting now would reload the page instead of creating an invite
    await expect(create).toBeDisabled();

    release();
    await create.click();
    await expect(page.getByRole("dialog").getByTestId("invite-link")).toBeVisible();
    await expect(page).toHaveURL(/\/users\/invites\/$/);
  });
});

test.describe("with only a refresh token left", { tag: ["@users", "@auth"] }, () => {
  for (const [path, expected] of [
    ["/users/login/", /\/users\/profile\//],
    ["/users/signup/", /\/users\/profile\//],
    // A plain user is sent on from the GM view to their profile
    ["/masters/", /\/users\/profile\//],
  ] as const) {
    test(`${path} restores the session instead of showing its form`, async ({ page, context }) => {
      await signup(page, User.createRandom());
      await context.clearCookies({ name: "access-token" });

      await page.goto(path);
      await page.waitForURL(expected);
      expect((await context.cookies()).map((cookie) => cookie.name)).toContain("access-token");
    });
  }
});
