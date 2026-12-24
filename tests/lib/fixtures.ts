import { test as base, expect, type BrowserContext, type BrowserContextOptions, type Page } from "@playwright/test";
import { apiFixtures, type ApiFixtures } from "./api/fixtures";

/**
 * Not errors of the app: the browser logs a failed resource for every 4xx / 5xx response, which the app decides about
 * itself, and WebKit throws the ResizeObserver notice when a resize just waits for the next frame.
 */
const browserNoise = /^Failed to load resource|ResizeObserver loop completed with undelivered notifications/;

/**
 * Playwright"s `test`, which fails when a page has an uncaught error or logs one with `console.error`, also in the
 * contexts the test opens itself. A test that provokes one on purpose names it, as one expression:
 * `test.use({ allowedErrors: /could not check the invite/ })`.
 */
export const test = base.extend<ApiFixtures>(apiFixtures).extend<{
  allowedErrors: RegExp | null;
  failOnPageErrors: void;
  /** Opens a page in a browser context of its own, such as for a second user. It is closed after the test */
  openPage: (options?: BrowserContextOptions) => Promise<Page>;
}>({
  allowedErrors: [null, { option: true }],

  failOnPageErrors: [
    async ({ browser, context, allowedErrors }, use) => {
      const errors: string[] = [];
      const report = (url: string | undefined, message: string) => {
        if (!browserNoise.test(message) && !allowedErrors?.test(message)) {
          errors.push(`${url ?? "unknown page"}: ${message}`);
        }
      };
      const watch = (watched: BrowserContext) => {
        watched.on("weberror", (error) => report(error.page()?.url(), `uncaught ${error.error()}`));
        watched.on("console", (message) => {
          if (message.type() === "error") report(message.page()?.url(), message.text());
        });
      };

      watch(context);
      const newContext = browser.newContext;
      browser.newContext = async (options) => {
        const opened = await newContext.call(browser, options);
        watch(opened);

        return opened;
      };

      await use();

      browser.newContext = newContext;
      expect(errors, "errors in the browser").toEqual([]);
    },
    { auto: true },
  ],

  // After failOnPageErrors, which watches the contexts opened from then on
  openPage: async ({ browser, failOnPageErrors: _ }, use) => {
    const contexts: BrowserContext[] = [];
    await use(async (options) => {
      const context = await browser.newContext(options);
      contexts.push(context);

      return context.newPage();
    });

    for (const context of contexts) await context.close();
  },
});

export { expect };
