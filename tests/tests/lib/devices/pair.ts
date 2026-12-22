import { type APIRequestContext, type Browser, type Page } from "@playwright/test";
import { callRPC } from "../api/client";
import { expect } from "../fixtures";

/**
 * Opens a touch screen in its own browser context, pairs it as the device with the given ID and returns its page,
 * which then shows the screen. The token must be of an admin or GM.
 */
export async function pairTouchScreen(
  browser: Browser,
  request: APIRequestContext,
  token: string,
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
  const code = page.getByTestId("pairing-code");
  await expect(code).toHaveText(/\d{4}/);
  await callRPC(
    request,
    "devices.v1.DeviceService/Confirm",
    { code: (await code.textContent())!.trim(), name: deviceId },
    token,
  );
  await page.waitForURL(/\/views\/devices\//);

  return page;
}
