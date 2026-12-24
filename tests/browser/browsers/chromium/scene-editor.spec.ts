import { expect, test } from "../../../lib/fixtures";
import { User } from "../../../lib/users/create";
import { login } from "../../../lib/users/login";

// These write the server's scene and room files. Scenes get a unique ID, and the room keeps what other tests use.
// Nothing is activated, so tests that share the active scene are not disturbed

test.describe("scene editor", { tag: ["@scenes", "@editor"] }, () => {
  test("creates a scene with a variant, saves it and previews it", async ({ page }) => {
    const id = `editor-${Date.now()}`;
    await login(page, User.createAdmin());

    await test.step("by filling in a new scene", async () => {
      await page.goto("/views/game-master/");
      await page.getByRole("link", { name: "New scene" }).click();
      await page.getByRole("textbox", { name: "ID (file name)" }).fill(id);
      await page.getByRole("textbox", { name: "Name", exact: true }).fill(`Editor ${id}`);

      await page.getByRole("button", { name: "Add entity" }).click();
      await page.getByRole("textbox", { name: "Entity ID" }).fill("goblin");
      await page.getByRole("textbox", { name: "Entity name" }).fill("Goblin");

      await page.getByRole("combobox", { name: "New screens target" }).fill("table");
      await page.getByRole("button", { name: "Add screens target" }).click();
      await page.getByRole("combobox", { name: "New lights target" }).fill("ambient");
      await page.getByRole("button", { name: "Add lights target" }).click();
    });

    await test.step("by adding a night variant that dims the light", async () => {
      await page.getByRole("textbox", { name: "New variant ID" }).fill("night");
      await page.getByRole("button", { name: "Add variant" }).click();
      await page.getByRole("combobox", { name: "New lights target" }).fill("ambient");
      await page.getByRole("button", { name: "Add lights target" }).click();
      await page.getByTestId("lights-ambient").getByRole("spinbutton", { name: "Brightness" }).fill("0.2");
    });

    await test.step("by saving it", async () => {
      await page.getByRole("button", { name: "Save" }).click();
      await expect(page.getByRole("status").filter({ hasText: "Saved" })).toBeVisible();
    });

    await test.step("by reading it back from the file", async () => {
      await page.reload();
      await expect(page.getByRole("textbox", { name: "Entity ID" })).toHaveValue("goblin");
      await page.getByRole("button", { name: "night", exact: true }).click();
      await expect(
        page.getByTestId("lights-ambient").getByRole("spinbutton", { name: "Brightness" }),
      ).toHaveValue("0.2");
    });

    await test.step("by previewing the variant", async () => {
      await page.getByRole("combobox", { name: "Variant to preview" }).selectOption("night");
      await page.getByRole("button", { name: "Preview" }).click();
      await expect(page.getByTestId("preview-screen-table").locator("canvas")).toBeVisible();
      await expect(page.getByTestId("preview-light-ambient")).toContainText("on, 20%");
    });
  });

  test("shows a scene of a content pack without letting it change", async ({ page }) => {
    await login(page, User.createAdmin());
    await page.goto("/views/game-master/scene/?id=goblin-caves:goblin-lair");

    await expect(page.getByRole("textbox", { name: "Name", exact: true })).toBeDisabled();
    await expect(page.getByRole("button", { name: "Save" })).toHaveCount(0);

    await test.step("by still showing its variants", async () => {
      await page.getByRole("button", { name: "Dark", exact: true }).click();
      await expect(page.getByRole("textbox", { name: "Variant name" })).toHaveValue("Dark");
      await expect(page.getByRole("textbox", { name: "Variant name" })).toBeDisabled();
      await expect(page.getByRole("button", { name: "Add variant" })).toBeDisabled();
    });

    await test.step("by previewing it", async () => {
      await page.getByRole("button", { name: "Preview" }).click();
      await expect(page.getByTestId("preview-screen-table").locator("canvas")).toBeVisible();
    });
  });

  test("edits tokens, tags and instruction fields, and deletes the scene", async ({ page }) => {
    const id = `editor-fields-${Date.now()}`;
    await login(page, User.createAdmin());
    await page.goto("/views/game-master/scene/");

    await test.step("by giving a new scene a token of its own", async () => {
      await page.getByRole("textbox", { name: "ID (file name)" }).fill(id);
      await page.getByRole("textbox", { name: "New token ID" }).fill("goblin");
      await page.getByRole("button", { name: "Add token" }).click();
      await page.getByTestId("scene-token-goblin").getByRole("button", { name: "Add look" }).click();
      await page.getByRole("button", { name: "Add entity" }).click();
      await page.getByRole("textbox", { name: "Entity ID" }).fill("goblin");
      await page.getByRole("combobox", { name: "Token" }).selectOption("t:goblin");
    });

    await test.step("by filling in the other fields", async () => {
      await page.getByRole("combobox", { name: "New screens target" }).fill("table");
      await page.getByRole("button", { name: "Add screens target" }).click();
      const screen = page.getByTestId("screens-table");
      await screen.getByRole("button", { name: "Add to params" }).click();
      await screen.getByRole("textbox", { name: "Params name" }).fill("grid");
      await screen.getByRole("textbox", { name: "Params value" }).fill("off");

      await page.getByRole("combobox", { name: "New lights target" }).fill("ambient");
      await page.getByRole("button", { name: "Add lights target" }).click();
      await page.getByTestId("lights-ambient").getByRole("textbox", { name: "Effect" }).fill("candle");
      const fade = page.getByTestId("lights-ambient").getByRole("spinbutton", { name: "Fade (seconds)", exact: true });
      await fade.pressSequentially("1.5");
      await fade.blur();

      await page.getByRole("combobox", { name: "New music target" }).fill("music");
      await page.getByRole("button", { name: "Add music target" }).click();
      await page.getByTestId("music-music").getByRole("checkbox", { name: "Shuffle" }).check();

      await page.getByRole("textbox", { name: "New variant ID" }).fill("night");
      await page.getByRole("button", { name: "Add variant" }).click();
      await page.getByRole("button", { name: "Add to tags" }).click();
      await page.getByRole("textbox", { name: "Tags name" }).fill("time");
      await page.getByRole("textbox", { name: "Tags value" }).fill("night");
    });

    await test.step("by saving and reading it back", async () => {
      await page.getByRole("button", { name: "Save" }).click();
      await expect(page.getByRole("status").filter({ hasText: "Saved" })).toBeVisible();
      await page.reload();
      await expect(page.getByRole("combobox", { name: "Token" })).toHaveValue("t:goblin");
      await expect(page.getByRole("textbox", { name: "Params value" })).toHaveValue("off");
      await expect(page.getByRole("textbox", { name: "Effect" })).toHaveValue("candle");
      await expect(page.getByRole("spinbutton", { name: "Fade (seconds)", exact: true })).toHaveValue("1.5");
      await expect(page.getByRole("checkbox", { name: "Shuffle" })).toBeChecked();
      await page.getByRole("button", { name: "night", exact: true }).click();
      await expect(page.getByRole("textbox", { name: "Tags value" })).toHaveValue("night");
    });

    await test.step("by warning before unsaved changes are left", async () => {
      await page.getByRole("textbox", { name: "Name", exact: true }).fill("Not saved");
      const asked = page.waitForEvent("dialog");
      const click = page.getByRole("link", { name: "Back to scenes" }).click();
      await (await asked).dismiss();
      await click;
      await expect(page.getByRole("textbox", { name: "Name", exact: true })).toHaveValue("Not saved");
    });

    await test.step("by deleting it after a confirmation", async () => {
      await page.getByRole("button", { name: "Delete scene" }).click();
      await page.getByRole("dialog").getByRole("button", { name: "Delete", exact: true }).click();
      await page.waitForURL(/\/views\/game-master\/$/);
      await expect(page.getByRole("link", { name: "New scene" })).toBeVisible();
      await page.goto(`/views/game-master/scene/?id=${id}`);
      await expect(page.getByText(/not found/i)).toBeVisible();
    });
  });

  test("offers the files of the scene, the shared folders and the packs for an asset", async ({ page }) => {
    const id = `editor-asset-${Date.now()}`;
    const asset = () => page.getByTestId("screens-table").getByRole("combobox", { name: "Asset" });
    await login(page, User.createAdmin());

    await test.step("by keeping what a scene has, without seeing that as a change", async () => {
      await page.goto("/views/game-master/scene/?id=example-tavern");
      await expect(asset().locator("option", { hasText: "maps/tavern-night.map.json" })).toBeAttached();
      await expect(asset()).toHaveValue("maps/tavern.map.json");
      // A warning would be dismissed, keeping the editor open
      await page.getByRole("link", { name: "Back to scenes" }).click();
      await page.waitForURL(/\/views\/game-master\/$/);
    });

    await test.step("by picking a file of a content pack and saving it", async () => {
      await page.goto("/views/game-master/scene/");
      await page.getByRole("textbox", { name: "ID (file name)" }).fill(id);
      await page.getByRole("combobox", { name: "New screens target" }).fill("table");
      await page.getByRole("button", { name: "Add screens target" }).click();
      await asset().selectOption("goblin-caves:shared:/goblin.svg");
      await page.getByRole("button", { name: "Save" }).click();
      await expect(page.getByRole("status").filter({ hasText: "Saved" })).toBeVisible();
      await page.reload();
      await expect(asset()).toHaveValue("goblin-caves:shared:/goblin.svg");
    });
  });

  test("adds a light to the room", async ({ page }) => {
    const id = `editor-light-${Date.now()}`;
    await login(page, User.createAdmin());
    await page.goto("/views/game-master/room/");

    await test.step("by adding the device and binding it to a target", async () => {
      await page.getByRole("textbox", { name: "New device ID" }).fill(id);
      await page.getByRole("combobox", { name: "New device kind" }).selectOption("light");
      await page.getByRole("button", { name: "Add device" }).click();
      await page.getByRole("textbox", { name: "New target name" }).fill(id);
      await page.getByRole("button", { name: "Add target" }).click();
      await page.getByTestId(`binding-${id}`).getByRole("checkbox", { name: id }).check();
      await page.getByRole("button", { name: "Save" }).click();
      await expect(page.getByRole("status").filter({ hasText: "Saved" })).toBeVisible();
    });

    await test.step("by reading it back from the file", async () => {
      await page.reload();
      await expect(page.getByTestId(`room-${id}`)).toBeVisible();
      await expect(page.getByTestId(`binding-${id}`).getByRole("checkbox", { name: id })).toBeChecked();
    });

    await test.step("by removing it again", async () => {
      await page.getByTestId(`room-${id}`).getByRole("button", { name: "Remove device" }).click();
      await page.getByTestId(`binding-${id}`).getByRole("button", { name: "Remove target" }).click();
      await page.getByRole("button", { name: "Save" }).click();
      await expect(page.getByRole("status").filter({ hasText: "Saved" })).toBeVisible();
      await page.reload();
      await expect(page.getByRole("textbox", { name: "Room name" })).toBeVisible();
      await expect(page.getByTestId(`room-${id}`)).toHaveCount(0);
    });
  });
});
