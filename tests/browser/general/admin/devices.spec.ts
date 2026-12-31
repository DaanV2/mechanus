import { type Page } from "@playwright/test";
import { readPairingCode } from "../../../lib/devices/pair";
import { expect, test } from "../../../lib/fixtures";
import { User } from "../../../lib/users/create";
import { login } from "../../../lib/users/login";

// Devices are refused on purpose here: without credentials, and once revoked
test.use({ allowedErrors: /\/api\/v1\/screen\/|could not refresh the device token/ });

/** Opens the pairing page as a new device would, `page` being one in a browser context of its own */
async function openPairingPage(page: Page): Promise<Page> {
  await page.goto("/devices/pair/");

  return page;
}

async function deviceIdOf(device: Page): Promise<string> {
  const id = await device.evaluate(() => localStorage.getItem("device-id"));
  expect(id).toBeTruthy();

  return id ?? "";
}

async function confirm(admin: Page, code: string, name: string): Promise<void> {
  await admin.goto("/devices/");
  await admin.getByRole("textbox", { name: "Pairing code" }).fill(code);
  await admin.getByRole("textbox", { name: "Device name" }).fill(name);
  await admin.getByRole("button", { name: "Pair device" }).click();
}

test.describe("devices", { tag: ["@devices", "@admin", "@auth"] }, () => {
  test("an admin sees where other devices can open the app", async ({ page }) => {
    await login(page, User.createAdmin());
    await page.goto("/devices/");

    const { port } = new URL(page.url());
    const name = `http://mechanus.local:${port}`;

    await expect(page.getByRole("radio", { name })).toBeChecked();
    await expect(page.getByRole("img", { name: `QR code of ${name}` })).toBeVisible();
  });

  test("a device pairs with a code, connects, and goes back to pairing when revoked", async ({ openPage, page }) => {
    const name = "TV " + crypto.randomUUID().slice(0, 8);
    const device = await openPairingPage(await openPage());
    const code = await readPairingCode(device);
    const id = await deviceIdOf(device);
    const row = page.getByTestId(`device-${id}`);

    await test.step("by entering the code as the admin", async () => {
      await login(page, User.createAdmin());
      await confirm(page, code, name);
      await expect(row).toContainText(name);
    });

    await test.step("by the device storing its token and showing its screen", async () => {
      await device.waitForURL(/\/views\/devices\//);
      expect(await device.evaluate(() => localStorage.getItem("device-token"))).toBeTruthy();
      await expect(device.getByText("Disconnected")).toHaveCount(0);
    });

    await test.step("by listing the device as connected", async () => {
      await expect(row).toContainText("Connected", { timeout: 15_000 });
    });

    await test.step("by the device staying paired after a reload", async () => {
      await device.reload();
      await device.waitForURL(/\/views\/devices\//);
    });

    await test.step("by revoking the device", async () => {
      await row.getByRole("button", { name: "Revoke" }).click();
      await expect(row).toHaveCount(0);
    });

    await test.step("by the device dropping back to the pairing page with a new code", async () => {
      await device.waitForURL(/\/devices\/pair\//, { timeout: 15_000 });
      await readPairingCode(device);
      expect(await device.evaluate(() => localStorage.getItem("device-token"))).toBeNull();
    });
  });

  test("a device can be bound to a target", async ({ openPage, page }) => {
    const name = "TV " + crypto.randomUUID().slice(0, 8);
    const device = await openPairingPage(await openPage());
    const code = await readPairingCode(device);
    const row = page.getByTestId(`device-${await deviceIdOf(device)}`);

    await login(page, User.createAdmin());
    await confirm(page, code, name);

    const target = row.getByRole("textbox", { name: `Target of ${name}` });
    await target.fill("table");
    // Leaving the field saves it, and reloading before the answer cancels that
    const bound = page.waitForResponse(/DeviceService\/Bind$/);
    await target.blur();
    expect((await bound).ok()).toBe(true);
    await expect(page.getByText("Device error")).toHaveCount(0);

    await page.reload();
    await expect(target).toHaveValue("table");

    await row.getByRole("button", { name: "Revoke" }).click();
  });

  test("a wrong code is refused", async ({ openPage, page }) => {
    const device = await openPairingPage(await openPage());
    const code = await readPairingCode(device);
    const wrong = code === "0000" ? "0001" : "0000";

    await login(page, User.createAdmin());
    await confirm(page, wrong, "Wrong TV");

    await expect(page.getByText("Device error")).toBeVisible();
    await expect(page.getByText("invalid or expired")).toBeVisible();
    await expect(device).toHaveURL(/\/devices\/pair\//);
  });

  test("the devices page is only for admins", async ({ page, newActor }) => {
    await login(page, await newActor());
    await page.goto("/devices/");
    await page.waitForURL(/\/users\/profile\//);
  });

  test("a device without credentials is sent to pairing instead of connecting", async ({ openPage }) => {
    const device = await openPage();

    await device.goto("/views/devices/");
    await device.waitForURL(/\/devices\/pair\//);
    await readPairingCode(device);
  });

  test("the screen WebSocket refuses a connection without credentials", async ({ openPage }) => {
    const device = await openPairingPage(await openPage());

    const opened = await device.evaluate(
      () =>
        new Promise<boolean>((resolve) => {
          const socket = new WebSocket(`ws://${location.host}/api/v1/screen/tv-1/conn?deviceId=tv-1`);
          socket.onopen = () => resolve(true);
          socket.onerror = () => resolve(false);
        }),
    );
    expect(opened).toBe(false);
  });
});
