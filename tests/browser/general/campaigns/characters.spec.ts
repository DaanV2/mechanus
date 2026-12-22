import { expect, test } from "../../../lib/fixtures";
import { Campaign } from "../../../lib/api/campaigns";
import { createUserAndLogin } from "../../../lib/api/client";
import { User } from "../../../lib/users/create";
import { login } from "../../../lib/users/login";

test.describe("characters", { tag: ["@campaigns"] }, () => {
  test("a player manages their characters, which other players can't", async ({
    browser,
    page,
    request,
  }) => {
    const owner = User.createRandom();
    const player = User.createRandom();
    const ownerToken = await createUserAndLogin(request, owner);
    const campaign = await Campaign.create(request, ownerToken);
    await createUserAndLogin(request, player);
    await Campaign.addPlayer(request, ownerToken, campaign.id, player.name);

    await login(page, player);
    await page.goto(`/campaigns/view/?id=${campaign.id}`);
    const characters = page.getByRole("list", { name: "Characters" });

    await test.step("by creating one", async () => {
      await page.getByRole("textbox", { name: "Character name" }).fill("Aragorn");
      await page.getByRole("button", { name: "Add character" }).click();
      await expect(characters).toContainText("Aragorn");
      await expect(characters).toContainText(player.name);
    });

    await test.step("by renaming it", async () => {
      await characters.getByRole("button", { name: "Rename Aragorn" }).click();
      await characters.getByRole("textbox", { name: "New name" }).fill("Strider");
      await characters.getByRole("button", { name: "Save" }).click();
      await expect(characters).toContainText("Strider");
    });

    await test.step("by another player only seeing it", async () => {
      const context = await browser.newContext();
      const other = await context.newPage();
      await login(other, owner);
      await other.goto(`/campaigns/view/?id=${campaign.id}`);
      const list = other.getByRole("list", { name: "Characters" });
      await expect(list).toContainText("Strider");
      await expect(list.getByRole("button")).toHaveCount(0);
      await context.close();
    });

    await test.step("by deleting it", async () => {
      await characters.getByRole("button", { name: "Delete Strider" }).click();
      await expect(characters).toContainText("No characters yet");
    });
  });
});
