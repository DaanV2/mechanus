import { expect, test } from "../../../lib/fixtures";
import { User } from "../../../lib/users/create";
import { login } from "../../../lib/users/login";

// The example content pack from docs/examples/battlemap/packs
const PACK = "goblin-caves";
const BADGE = `Pack: ${PACK}`;

test.describe("content packs", { tag: ["@scenes", "@assets"] }, () => {
  test("shows which pack a scene and an asset come from", async ({ page }) => {
    await login(page, User.createAdmin());
    await page.goto("/views/game-master/");

    await test.step("the scene of the pack is marked in the scene list", async () => {
      await expect(page.getByText("Goblin lair", { exact: true })).toBeVisible();
      await expect(page.getByTestId("pack-badge").filter({ hasText: BADGE })).toBeVisible();
    });

    await page.getByRole("link", { name: "Manage assets" }).click();
    const location = page.getByLabel("Location");

    await test.step("the assets of its scene are marked", async () => {
      await location.selectOption({ label: `Scene: Goblin lair (pack ${PACK})` });
      await expect(page.getByTestId("asset-lair.svg")).toContainText(BADGE);
    });

    await test.step("the pack's shared assets are referred to with the pack", async () => {
      await location.selectOption({ label: `Pack ${PACK}: shared` });
      const torch = page.getByTestId("asset-torch.svg");
      await expect(torch).toContainText(`${PACK}:shared:/torch.svg`);
      await expect(torch).toContainText(BADGE);
    });

    await test.step("the GM's own shared assets aren't marked", async () => {
      await location.selectOption({ label: "Shared (all scenes)" });
      await expect(page.getByTestId("asset-props/barrel.svg")).toBeVisible();
      await expect(page.getByTestId("asset-props/barrel.svg").getByTestId("pack-badge")).toHaveCount(0);
    });
  });
});
