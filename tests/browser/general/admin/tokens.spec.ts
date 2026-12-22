import { expect, test } from "../../../lib/fixtures";
import { User } from "../../../lib/users/create";
import { login } from "../../../lib/users/login";

// A 1 x 1 pixel PNG
const PNG = Buffer.from(
  "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhWE6WQAAAABJRU5ErkJggg==",
  "base64",
);

test.describe("shared tokens", { tag: ["@scenes", "@assets"] }, () => {
  test("a GM creates, changes and deletes a token", async ({ page }) => {
    // Unique per run, as the server keeps the files
    const unique = crypto.randomUUID();
    const image = `token-${unique}.png`;
    const id = `monsters/goblin-${unique}`;

    await login(page, User.createAdmin());
    await page.goto("/views/game-master/assets/");
    await expect(page.getByRole("table")).toBeVisible();
    await page.getByLabel("Files").setInputFiles({ name: image, mimeType: "image/png", buffer: PNG });
    await page.getByRole("button", { name: "Upload" }).click();
    await expect(page.getByTestId(`asset-maps/${image}`)).toBeVisible();

    await page.goto("/views/game-master/tokens/");
    const list = page.getByRole("list", { name: "Shared tokens" });

    await test.step("by creating it", async () => {
      await page.getByRole("button", { name: "New token" }).click();
      await page.getByRole("textbox", { name: "ID" }).fill(id);
      await page.getByRole("textbox", { name: "Token name" }).fill("Goblin");
      await page.getByRole("button", { name: "Add look" }).click();
      await page.getByLabel("Image").selectOption({ label: `maps/${image}` });
      await page.getByRole("button", { name: "Save token" }).click();
      await expect(page.getByRole("status")).toHaveText("Token saved");
      await expect(list).toContainText(id);
    });

    await test.step("by changing it", async () => {
      await page.reload();
      await list.getByRole("button", { name: `Edit ${id}` }).click();
      await expect(page.getByLabel("Look name")).toHaveValue("normal");
      await page.getByRole("textbox", { name: "Token name" }).fill("Goblin chief");
      await page.getByRole("button", { name: "Save token" }).click();
      await expect(page.getByRole("status")).toHaveText("Token saved");
      await expect(list).toContainText("Goblin chief");
    });

    await test.step("by deleting it", async () => {
      await list.getByRole("button", { name: `Delete ${id}` }).click();
      await page.getByRole("dialog").getByRole("button", { name: "Delete token" }).click();
      await expect(list).not.toContainText(id);
    });
  });
});
