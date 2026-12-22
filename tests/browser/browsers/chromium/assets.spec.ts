import { type Page } from "@playwright/test";
import { expect, test } from "../../../lib/fixtures";
import { User } from "../../../lib/users/create";
import { login } from "../../../lib/users/login";

// The example scene from docs/examples/battlemap
const SCENE = "Scene: Example tavern";
const SHARED = "Shared (all scenes)";

// A 1 x 1 pixel PNG
const PNG = Buffer.from(
  "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhWE6WQAAAABJRU5ErkJggg==",
  "base64",
);

/** Opens the asset browser from the GM view, as a logged in user */
async function openAssets(page: Page) {
  await login(page, User.createAdmin());
  await page.goto("/views/game-master/");
  await page.getByRole("link", { name: "Manage assets" }).click();
  await expect(page.getByRole("heading", { name: "Assets" })).toBeVisible();
  await expect(page.getByRole("table")).toBeVisible();
}

async function upload(page: Page, name: string, mimeType = "image/png") {
  await page.getByLabel("Files").setInputFiles({ name, mimeType, buffer: PNG });
  await page.getByRole("button", { name: "Upload" }).click();
}

/** Where the preview of a listed asset is loaded from */
async function previewURL(page: Page, path: string): Promise<string> {
  const source = await page.getByRole("img", { name: `Preview of ${path}` }).getAttribute("src");
  expect(source).toBeTruthy();

  return source!;
}

test.describe("asset browser", { tag: ["@scenes", "@assets"] }, () => {
  test("uploads a map to a scene and renames it", async ({ page, request }) => {
    // Unique per run, as the server keeps the files
    const name = `cave-${crypto.randomUUID()}.png`;
    const path = `maps/${name}`;
    const renamed = `maps/grotto-${name}`;
    await openAssets(page);

    await test.step("by uploading it to the maps folder of the scene", async () => {
      await page.getByLabel("Location").selectOption({ label: SCENE });
      await expect(page.getByTestId("asset-images/floor.svg")).toBeVisible();
      await expect(page.getByLabel("Folder")).toHaveValue("maps");
      await upload(page, name);
    });

    await test.step("it is listed with the reference the scene uses, and served", async () => {
      await expect(page.getByTestId(`asset-${path}`)).toContainText(path);
      const response = await request.get(await previewURL(page, path));
      expect(response.status()).toBe(200);
      expect(response.headers()["content-type"]).toBe("image/png");
      expect(await response.body()).toEqual(PNG);
    });

    await test.step("the battle map files aren't offered", async () => {
      await expect(page.getByTestId("asset-maps/tavern.map.json")).toHaveCount(0);
    });

    await test.step("uploading it again is refused", async () => {
      await upload(page, name);
      await expect(page.getByRole("alert")).toContainText("there already is a file with this name");
    });

    await test.step("renaming it", async () => {
      await page.getByTestId(`asset-${path}`).getByRole("button", { name: "Rename" }).click();
      const dialog = page.getByRole("dialog");
      await dialog.getByLabel("New path").fill(renamed);
      await dialog.getByRole("button", { name: "Save" }).click();
      await expect(page.getByTestId(`asset-${renamed}`)).toBeVisible();
      await expect(page.getByTestId(`asset-${path}`)).toHaveCount(0);
    });

    await test.step("and cleaning up", async () => {
      await page.getByTestId(`asset-${renamed}`).getByRole("button", { name: "Delete" }).click();
      await page.getByRole("dialog").getByRole("button", { name: "Delete" }).click();
      await expect(page.getByTestId(`asset-${renamed}`)).toHaveCount(0);
    });
  });

  test("uploads and deletes a shared asset", async ({ page, request }) => {
    const name = `barrel-${crypto.randomUUID()}.png`;
    const path = `e2e/${name}`;
    let url = "";
    await openAssets(page);

    await test.step("by uploading it to a folder of the shared assets", async () => {
      await expect(page.getByLabel("Location")).toHaveValue("");
      await expect(page.getByLabel("Location")).toContainText(SHARED);
      await page.getByLabel("Folder").fill("e2e");
      await upload(page, name);
      await expect(page.getByTestId(`asset-${path}`)).toContainText(`shared:/${path}`);
      url = await previewURL(page, path);
      expect((await request.get(url)).status()).toBe(200);
    });

    await test.step("cancelling a delete keeps it", async () => {
      await page.getByTestId(`asset-${path}`).getByRole("button", { name: "Delete" }).click();
      await page.getByRole("dialog").getByRole("button", { name: "Cancel" }).click();
      await expect(page.getByTestId(`asset-${path}`)).toBeVisible();
    });

    await test.step("deleting it removes it from the list, and it is no longer served", async () => {
      await page.getByTestId(`asset-${path}`).getByRole("button", { name: "Delete" }).click();
      await page.getByRole("dialog").getByRole("button", { name: "Delete" }).click();
      await expect(page.getByTestId(`asset-${path}`)).toHaveCount(0);
      expect((await request.get(url)).status()).toBe(404);
    });
  });

  test("refuses files that aren't images or videos", async ({ page }) => {
    const name = `page-${crypto.randomUUID()}.html`;
    await openAssets(page);

    await upload(page, name, "text/html");

    await expect(page.getByRole("alert")).toContainText("unsupported file type");
    await expect(page.getByTestId(`asset-maps/${name}`)).toHaveCount(0);
  });
});
