import type { Page, Route } from "@playwright/test";

const SUBSCRIBE = "**/updates.v1.UpdateService/Subscribe";

/** A message of a Connect stream in JSON: a byte of flags and the length, followed by the message */
export function envelope(message: object, flags = 0): Buffer {
  const body = Buffer.from(JSON.stringify(message));
  const head = Buffer.alloc(5);
  head.writeUInt8(flags, 0);
  head.writeUInt32BE(body.length, 1);

  return Buffer.concat([head, body]);
}

const END = 2; // The flag of the last message, which holds the error

/** Answers a subscription with a stream that is confirmed and then lost, or that is refused with the error code */
export async function endStream(route: Route, refusal?: string): Promise<void> {
  const body = refusal
    ? envelope({ error: { code: refusal } }, END)
    : Buffer.concat([envelope({}), envelope({}, END)]);
  await route.fulfill({ contentType: "application/connect+json", body });
}

/** Lets the test decide about every subscription of the page, counted from 1 */
export async function onSubscribe(page: Page, handle: (route: Route, count: number) => Promise<void>): Promise<void> {
  let count = 0;
  await page.route(SUBSCRIBE, (route) => handle(route, ++count));
}

/** Waits until the page follows changes: what the test changes next is told to it */
export function subscribed(page: Page) {
  return page.waitForResponse((response) => response.url().endsWith("updates.v1.UpdateService/Subscribe"));
}

/** Pretends the tab is hidden or shown again, which Playwright can't do for real */
export async function setVisible(page: Page, visible: boolean): Promise<void> {
  await page.evaluate((state) => {
    Object.defineProperty(document, "visibilityState", { configurable: true, get: () => state });
    document.dispatchEvent(new Event("visibilitychange"));
  }, visible ? "visible" : "hidden");
}
