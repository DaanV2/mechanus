import { expect, test } from "../../lib/fixtures";
import { Campaign } from "../../lib/api/campaigns";
import { createUserAndLogin, login as apiLogin } from "../../lib/api/client";
import { User } from "../../lib/users/create";
import { login } from "../../lib/users/login";

// A 1 x 1 pixel PNG
const PNG = Buffer.from(
  "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhWE6WQAAAABJRU5ErkJggg==",
  "base64",
);

test.describe("campaign journal", { tag: ["@campaigns"] }, () => {
  test("a GM writes entries, a player takes notes", async ({
    browser,
    page,
    request,
  }) => {
    const gm = User.createAdmin();
    const player = User.createRandom();
    const gmToken = await apiLogin(request, gm);
    const campaign = await Campaign.create(request, gmToken);
    await createUserAndLogin(request, player);
    await Campaign.addPlayer(request, gmToken, campaign.id, player.name);

    // Unique per run, as the server keeps the files
    const image = `journal-${crypto.randomUUID()}.png`;
    const upload = await request.post(`/api/assets/upload?path=${image}`, {
      headers: { Authorization: `Bearer ${gmToken}` },
      data: PNG,
    });
    expect(upload.ok(), await upload.text()).toBeTruthy();

    await login(page, gm);
    await page.goto(`/campaigns/view/?id=${campaign.id}`);
    await page.getByRole("link", { name: "Open journal" }).click();

    await test.step("by the GM creating a visible and a hidden entry", async () => {
      await page.getByRole("button", { name: "New entry" }).click();
      await page.getByRole("textbox", { name: "Title" }).fill("The old map");
      await page.getByRole("textbox", { name: "Text" }).fill("Found in the cellar");
      await page.getByLabel("Image (from the shared assets)").selectOption(`shared:/${image}`);
      await page.getByRole("button", { name: "Save" }).click();
      await expect(page.getByRole("img", { name: "The old map" })).toBeVisible();

      await page.getByRole("button", { name: "New entry" }).click();
      await page.getByRole("textbox", { name: "Title" }).fill("The traitor");
      await page.getByRole("checkbox", { name: "Hidden, only GMs see it" }).check();
      await page.getByRole("button", { name: "Save" }).click();
      await expect(page.getByRole("article", { name: "The traitor" })).toContainText("Hidden");
    });

    const context = await browser.newContext();
    const other = await context.newPage();
    await login(other, player);
    await other.goto(`/campaigns/journal/?id=${campaign.id}`);
    const map = other.getByRole("article", { name: "The old map" });

    await test.step("by the player only seeing the visible one", async () => {
      await expect(map).toContainText("Found in the cellar");
      await expect(other.getByRole("article")).toHaveCount(1);
      await expect(other.getByRole("button", { name: "New entry" })).toHaveCount(0);
      await expect(map.getByRole("button", { name: "Edit entry" })).toHaveCount(0);
    });

    await test.step("by the player adding a private note", async () => {
      await map.getByRole("textbox", { name: "New note on The old map" }).fill("Check the well");
      await map.getByRole("button", { name: "Add note" }).click();
      const notes = map.getByRole("list", { name: "Notes on The old map" });
      await expect(notes).toContainText("Check the well");
      await expect(notes).toContainText("Private");
    });

    await test.step("by the player sharing it", async () => {
      await map.getByRole("button", { name: "Edit note" }).click();
      await map.getByRole("checkbox", { name: "Share with the party" }).first().check();
      await map.getByRole("button", { name: "Save note" }).click();
      await expect(map.getByRole("list", { name: "Notes on The old map" })).toContainText("Shared");
    });

    await test.step("by an unhidden entry showing up without a reload", async () => {
      await page
        .getByRole("article", { name: "The traitor" })
        .getByRole("button", { name: "Unhide" })
        .click();
      // The player's page reads the journal every 10 seconds
      await expect(other.getByRole("article", { name: "The traitor" })).toBeVisible({
        timeout: 25_000,
      });
    });

    await test.step("by the GM deleting an entry", async () => {
      await page
        .getByRole("article", { name: "The traitor" })
        .getByRole("button", { name: "Delete entry" })
        .click();
      await page.getByRole("dialog").getByRole("button", { name: "Delete", exact: true }).click();
      await expect(page.getByRole("article", { name: "The traitor" })).toHaveCount(0);
    });

    await context.close();
  });
});
