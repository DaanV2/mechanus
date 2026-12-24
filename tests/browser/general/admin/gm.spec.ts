import { expect, test } from "../../../lib/fixtures";
import { Campaign } from "../../../lib/api/campaigns";
import { User } from "../../../lib/users/create";
import { login, submitSignup } from "../../../lib/users/login";

test.describe("GM role", { tag: ["@users", "@admin", "@auth"] }, () => {
  test("an admin grants the gm role, which opens the GM view", async ({ openPage, page, newActor }) => {
    const user = await newActor();

    await test.step("by not letting a plain user into the GM view", async () => {
      const player = await openPage();
      await login(player, user);
      await player.goto("/views/game-master/");
      await player.waitForURL(/\/users\/profile\//);
      await player.context().close();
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
      const gm = await openPage();
      await login(gm, user);
      await gm.goto("/views/game-master/");
      await expect(gm.getByRole("link", { name: "Manage assets" })).toBeVisible();
    });
  });

  test("a GM invites a new player into a campaign", async ({ openPage, page, newActor }) => {
    const player = User.createRandom();
    const campaign = await Campaign.create(await newActor());
    const gm = await newActor({ roles: ["gm"] });
    let link = "";

    await test.step("by creating an invite for a campaign the GM is not in", async () => {
      await login(page, gm);
      await page.goto("/users/invites/");
      await page.getByTestId("invite-campaign").selectOption({ label: campaign.name });
      await page.getByRole("button", { name: "Create invite" }).click();
      link = await page.getByRole("dialog").getByTestId("invite-link").inputValue();
    });

    await test.step("by signing up with it, and being in the campaign", async () => {
      const playerPage = await openPage();
      await playerPage.goto(link);
      await submitSignup(playerPage, player);
      await playerPage.waitForURL(/\/users\/profile\//);
      await playerPage.goto("/campaigns/");
      await expect(playerPage.getByRole("link", { name: campaign.name })).toBeVisible();
    });
  });
});
