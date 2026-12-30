import { PNG } from "../../../lib/files";
import { expect, test } from "../../../lib/fixtures";
import { Campaign } from "../../../lib/api/campaigns";
import { Character } from "../../../lib/api/characters";
import { login } from "../../../lib/users/login";

test.describe("characters", { tag: ["@campaigns"] }, () => {
  test("a player gives their character a token with an uploaded image", async ({ page, newActor }) => {
    const player = await newActor();
    const campaign = await Campaign.create(player);
    await Character.create(player, campaign.id, "Aragorn");

    await login(page, player);
    await page.goto(`/campaigns/view/?id=${campaign.id}`);
    // The first list of images is held back, to upload while the panel is still loading
    const held = Promise.withResolvers<void>();
    await page.route(
      "**/campaigns.v1.CharacterService/ListImages",
      async (route) => {
        await held.promise;
        await route.continue();
      },
      { times: 1 },
    );
    await page.getByRole("list", { name: "Characters" }).getByRole("link", { name: "Aragorn" }).click();
    const editor = page.getByRole("form", { name: "Token of Aragorn" });

    await test.step("by uploading an image", async () => {
      const upload = page.getByLabel("Upload an image for Aragorn");
      await expect(upload).toBeEnabled();
      // Picked through the dialog, so that the control has to open it
      const chooser = page.waitForEvent("filechooser");
      await upload.click();
      await (await chooser).setFiles({ name: "ranger.png", mimeType: "image/png", buffer: PNG });
      const images = page.getByRole("list", { name: "Images of Aragorn" });
      await expect(images).toContainText("ranger.png");
      held.resolve();
      await expect(images).toContainText("ranger.png");
    });

    await test.step("and using it for a look", async () => {
      await editor.getByRole("button", { name: "Add look" }).click();
      await editor.getByLabel("Image").selectOption({ label: "ranger.png" });
      await editor.getByRole("button", { name: "Save token" }).click();
      await expect(page.getByRole("status")).toHaveText("Token saved");
    });

    await test.step("which is still there after reloading", async () => {
      await page.reload();
      await expect(editor.getByLabel("Look name")).toHaveValue("normal");
      await expect(editor.getByRole("img", { name: "Look normal" })).toBeVisible();
    });
  });

  test("a player manages their characters, which other players can't", async ({ openPage, page, newActor }) => {
    const owner = await newActor();
    const player = await newActor();
    const campaign = await Campaign.create(owner);
    await Campaign.addPlayer(owner, campaign.id, player.name);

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
      await characters.getByRole("link", { name: "Aragorn" }).click();
      const form = page.getByRole("form", { name: "Rename character" });
      await form.getByRole("textbox", { name: "Name" }).fill("Strider");
      await form.getByRole("button", { name: "Rename" }).click();
      await expect(page.getByRole("heading", { name: "Strider" })).toBeVisible();
    });
    const editUrl = page.url();

    await test.step("by another player only seeing it", async () => {
      const other = await openPage();
      await login(other, owner);
      await other.goto(`/campaigns/view/?id=${campaign.id}`);
      const list = other.getByRole("list", { name: "Characters" });
      await expect(list).toContainText("Strider");
      await expect(list.getByRole("button")).toHaveCount(0);
      await expect(list.getByRole("link")).toHaveCount(0);

      await other.goto(editUrl);
      await expect(other.getByRole("heading", { name: "Strider" })).toBeVisible();
      await expect(other.getByRole("link", { name: "Open journal" })).toBeVisible();
      await expect(other.getByRole("form")).toHaveCount(0);
      await expect(other.getByRole("button", { name: "Delete character" })).toHaveCount(0);
    });

    await test.step("by opening its journal", async () => {
      await page.getByRole("link", { name: "Open journal" }).click();
      await expect(page.getByRole("heading", { name: "Journal of Strider" })).toBeVisible();
      await page.goBack();
    });

    await test.step("by deleting it", async () => {
      await page.getByRole("button", { name: "Delete character" }).click();
      await expect(page.getByRole("heading", { name: "Your characters" })).toBeVisible();
      await expect(page.getByText("You have no characters yet.")).toBeVisible();
    });
  });

  test("the characters page lists only your own, of the campaigns you are in", async ({ page, newActor }) => {
    const owner = await newActor();
    const player = await newActor();
    const first = await Campaign.create(owner);
    const second = await Campaign.create(owner);
    for (const campaign of [first, second]) await Campaign.addPlayer(owner, campaign.id, player.name);
    await Character.create(player, first.id, "Aragorn");
    await Character.create(player, second.id, "Boromir");
    await Character.create(owner, first.id, "Elrond");

    await login(page, player);
    await page.goto("/characters/");
    const list = page.getByRole("list", { name: "Characters" });
    await expect(list.getByRole("link")).toHaveCount(2);
    await expect(list.getByRole("link", { name: /Aragorn/ })).toContainText(first.name);
    await expect(list.getByRole("link", { name: /Boromir/ })).toContainText(second.name);

    await page.goto(`/campaigns/view/?id=${second.id}`);
    await page.getByRole("button", { name: "Leave campaign" }).click();
    await expect(page).toHaveURL(/\/campaigns\/$/);
    await page.goto("/characters/");
    await expect(list.getByRole("link")).toHaveCount(1);
    await expect(list).not.toContainText("Boromir");

    await Campaign.addPlayer(owner, second.id, player.name);
    await page.reload();
    await expect(list.getByRole("link")).toHaveCount(2);
  });
});
