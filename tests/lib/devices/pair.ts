import { type Browser, type Page } from "@playwright/test";
import type { Actor } from "../api/actor";
import { expect } from "../fixtures";

/** Waits for the pairing page to show its code, and returns it */
export async function readPairingCode(page: Page): Promise<string> {
  const code = page.getByTestId("pairing-code");
  await expect(code).toHaveText(/^\s*\d{4}\s*$/);

  return (await code.textContent())!.trim();
}

/**
 * Opens a touch screen in its own browser context, pairs it as the device with the given ID and returns its page,
 * which then shows the screen. The actor must be an admin or GM.
 */
export async function pairTouchScreen(
  browser: Browser,
  actor: Actor,
  deviceId: string,
  options: { beforePairing?: (page: Page) => Promise<void> } = {},
): Promise<Page> {
  const context = await browser.newContext({ hasTouch: true, viewport: { width: 1280, height: 720 } });
  // Not on about:blank, which has no storage
  await context.addInitScript((id) => {
    if (location.protocol.startsWith("http")) localStorage.setItem("device-id", id);
  }, deviceId);
  const page = await context.newPage();
  await options.beforePairing?.(page);

  await page.goto("/devices/pair/");
  const code = await readPairingCode(page);
  await actor.call("devices.v1.DeviceService/Confirm", { code, name: deviceId });
  await page.waitForURL(/\/views\/devices\//);

  return page;
}
