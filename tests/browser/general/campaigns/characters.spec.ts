import { expect, test } from "../../../lib/fixtures";
import { Campaign } from "../../../lib/api/campaigns";
import { callRPC, createUserAndLogin } from "../../../lib/api/client";
import { User } from "../../../lib/users/create";
import { login } from "../../../lib/users/login";

// A 1 x 1 pixel PNG
const PNG = Buffer.from(
  "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhWE6WQAAAABJRU5ErkJggg==",
  "base64",
);

test.describe("characters", { tag: ["@campaigns"] }, () => {
  test("a player gives their character a token with an uploaded image", async ({
    page,
    request,
  }) => {
    const player = User.createRandom();
    const token = await createUserAndLogin(request, player);
    const campaign = await Campaign.create(request, token);
    await callRPC(
      request,
      "campaigns.v1.CharacterService/Create",
      { campaignId: campaign.id, name: "Aragorn" },
      token,
    );

    await login(page, player);
    await page.goto(`/campaigns/view/?id=${campaign.id}`);
    // The first list of images is held back, to upload while the panel is still loading
    const listImages = "**/campaigns.v1.CharacterService/ListImages";
    const held = Promise.withResolvers<void>();
    await page.route(
      listImages,
      async (route) => {
        await held.promise;
        await route.continue();
      },
      { times: 1 },
    );
    await page
      .getByRole("button", { name: "Edit the token of Aragorn" })
      .click();
    const editor = page.getByRole("form", { name: "Token of Aragorn" });

    await test.step("by uploading an image", async () => {
      const upload = page.getByLabel("Upload an image for Aragorn");
      await expect(upload).toBeEnabled();
      // Picked through the dialog, so that the control has to open it
      const chooser = page.waitForEvent("filechooser");
      await upload.click();
      await (
        await chooser
      ).setFiles({ name: "ranger.png", mimeType: "image/png", buffer: PNG });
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
      await page
        .getByRole("button", { name: "Edit the token of Aragorn" })
        .click();
      await expect(editor.getByLabel("Look name")).toHaveValue("normal");
      await expect(
        editor.getByRole("img", { name: "Look normal" }),
      ).toBeVisible();
    });
  });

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
      await page
        .getByRole("textbox", { name: "Character name" })
        .fill("Aragorn");
      await page.getByRole("button", { name: "Add character" }).click();
      await expect(characters).toContainText("Aragorn");
      await expect(characters).toContainText(player.name);
    });

    await test.step("by renaming it", async () => {
      await characters.getByRole("button", { name: "Rename Aragorn" }).click();
      await characters
        .getByRole("textbox", { name: "New name" })
        .fill("Strider");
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
