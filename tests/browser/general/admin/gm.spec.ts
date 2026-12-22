import { expect, test } from "../../../lib/fixtures";
import { Campaign } from "../../../lib/api/campaigns";
import { callRPC, createUserAndLogin, login as apiLogin } from "../../../lib/api/client";
import { User } from "../../../lib/users/create";
import { login } from "../../../lib/users/login";

test.describe("GM role", { tag: ["@users", "@admin", "@auth"] }, () => {
  test("an admin grants the gm role, which opens the GM view", async ({ browser, page }) => {
    const user = User.createRandom();

    await test.step("by not letting a plain user into the GM view", async () => {
      const context = await browser.newContext();
      const player = await context.newPage();
      await createUserAndLogin(context.request, user);
      await login(player, user);
      await player.goto("/views/game-master/");
      await player.waitForURL(/\/users\/profile\//);
      await context.close();
    });

    await test.step("by granting the gm role as the admin", async () => {
      await login(page, User.createAdmin());
      await page.goto("/users/");
      const row = page.getByRole("row").filter({ hasText: user.name });
      await row.getByRole("button", { name: `Edit roles of ${user.name}` }).click();
      const dialog = page.getByRole("dialog");
      await dialog.getByRole("checkbox", { name: "gm" }).check();
      await dialog.getByRole("button", { name: "Save" }).click();
      await expect(row).toContainText("gm");
    });

    await test.step("by opening the GM view as the new GM", async () => {
      const context = await browser.newContext();
      const gm = await context.newPage();
      await login(gm, user);
      await gm.goto("/views/game-master/");
      await expect(gm.getByRole("link", { name: "Manage assets" })).toBeVisible();
      await context.close();
    });
  });

  test("a GM invites a new player into a campaign", async ({ browser, page, request }) => {
    const gm = User.createRandom();
    const player = User.createRandom();
    const campaign = await Campaign.create(request, await createUserAndLogin(request, User.createRandom()));
    let link = "";

    await test.step("by making a GM", async () => {
      const admin = await apiLogin(request, User.createAdmin());
      await createUserAndLogin(request, gm);
      const { users } = await callRPC<{ users: { id: string; name: string }[] }>(
        request,
        "users.v1.UserService/List",
        {},
        admin,
      );
      const id = users.find((user) => user.name === gm.name)?.id;
      await callRPC(request, "users.v1.UserService/SetRoles", { id, roles: ["gm"] }, admin);
    });

    await test.step("by creating an invite for a campaign the GM is not in", async () => {
      await login(page, gm);
      await page.goto("/users/invites/");
      await page.getByTestId("invite-campaign").selectOption({ label: campaign.name });
      await page.getByRole("button", { name: "Create invite" }).click();
      link = await page.getByRole("dialog").getByTestId("invite-link").inputValue();
    });

    await test.step("by signing up with it, and being in the campaign", async () => {
      const context = await browser.newContext();
      const playerPage = await context.newPage();
      await playerPage.goto(link);
      await playerPage.getByRole("textbox", { name: "Your username" }).fill(player.name);
      await playerPage.getByRole("textbox", { name: "Your password" }).fill(player.password);
      await playerPage.getByRole("textbox", { name: "Confirm password" }).fill(player.password);
      await playerPage.getByRole("button", { name: "Signup" }).click();
      await playerPage.waitForURL(/\/users\/profile\//);
      await playerPage.goto("/campaigns/");
      await expect(playerPage.getByRole("link", { name: campaign.name })).toBeVisible();
      await context.close();
    });
  });
});
