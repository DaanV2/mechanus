import { type Page, type WebSocketRoute } from "@playwright/test";
import { login as apiLogin } from "../../../lib/api/client";
import { pairTouchScreen } from "../../../lib/devices/pair";
import { fingers } from "../../../lib/devices/touch";
import { expect, test } from "../../../lib/fixtures";
import { User } from "../../../lib/users/create";
import { login } from "../../../lib/users/login";

/** A screenshot takes seconds where the browser renders in software, such as on CI. */
const SLOW = { timeout: 15000 };

const TOUCH_NONE = 1;
const TOUCH_VIEW = 2;

// The screen's connection is mocked: a scene file can't name the campaign a test creates, and the tests share
// the one active scene. What the server puts on a board is covered by its component tests.

const HANDOUT_COLOR = [22, 163, 74];

// Just enough protobuf to send a ScreenState: every field used here is a string, a message or a small enum
function field(number: number, value: string | Buffer | number): Buffer {
  if (typeof value === "number") return Buffer.from([...varint(number << 3), ...varint(value)]);
  const bytes = Buffer.from(value);

  return Buffer.concat([Buffer.from([...varint((number << 3) | 2), ...varint(bytes.length)]), bytes]);
}

function varint(value: number): number[] {
  return value < 128 ? [value] : [(value % 128) + 128, ...varint(Math.floor(value / 128))];
}

const message = (...fields: Buffer[]) => Buffer.concat(fields);

/** A ServerMessages with one screen state showing an info board. */
function boardState(
  titles: string[],
  handout?: { title: string; text: string; image: string },
  touch?: number,
): Buffer {
  const entries = titles.map((title, i) => field(1, message(field(1, `entry-${i}`), field(2, title))));
  if (handout) {
    const image = message(field(2, handout.image), field(4, "image/png"));
    entries.push(
      field(2, message(field(1, "entry-0"), field(2, handout.title), field(3, handout.text), field(4, image))),
    );
  }
  // View{kind: VIEW_KIND_INFOBOARD, info_board} in ScreenState.view, in ServerMessage.screen_state
  const view = message(field(1, 3), field(6, message(...entries)));

  const state = [field(4, view), ...(touch ? [field(7, touch)] : [])];

  return field(1, field(7, message(...state)));
}

/** How many pixels of the part of the canvas, given in fractions of it, match. */
async function countPixels(page: Page, from: [number, number], to: [number, number], color: "handout" | "text") {
  const png = await page.locator("canvas").screenshot();

  return page.evaluate(
    async ({ data, from, to, color, expected }) => {
      const image = new Image();
      image.src = `data:image/png;base64,${data}`;
      await image.decode();

      const canvas = document.createElement("canvas");
      canvas.width = image.width;
      canvas.height = image.height;
      const context = canvas.getContext("2d")!;
      context.drawImage(image, 0, 0);
      const { data: pixels } = context.getImageData(
        from[0] * image.width,
        from[1] * image.height,
        (to[0] - from[0]) * image.width,
        (to[1] - from[1]) * image.height,
      );

      let count = 0;
      for (let i = 0; i < pixels.length; i += 4) {
        const rgb = [pixels[i], pixels[i + 1], pixels[i + 2]];
        const match =
          color === "text"
            ? rgb.every((v) => v > 120)
            : rgb.every((v, c) => Math.abs(v - expected[c]) <= 6);
        if (match) count++;
      }

      return count;
    },
    { data: png.toString("base64"), from, to, color, expected: HANDOUT_COLOR },
  );
}

test.describe("info board", { tag: ["@scenes", "@infoboard"] }, () => {
  test("lists the entries and shows the handout next to them", async ({ page }) => {
    test.setTimeout(60000);
    await login(page, User.createAdmin());

    const png = await page.evaluate((color) => {
      const canvas = document.createElement("canvas");
      canvas.width = canvas.height = 64;
      const context = canvas.getContext("2d")!;
      context.fillStyle = `rgb(${color.join(",")})`;
      context.fillRect(0, 0, 64, 64);

      return canvas.toDataURL().split(",")[1];
    }, HANDOUT_COLOR);
    await page.route("**/assets/test-handout.png", (route) =>
      route.fulfill({
        body: Buffer.from(png, "base64"),
        contentType: "image/png",
        headers: { "Access-Control-Allow-Origin": "*" },
      }),
    );

    let screen: WebSocketRoute | undefined;
    await page.routeWebSocket("**/api/v1/screen/**", (socket) => {
      screen = socket;
      socket.onMessage(() => socket.send(boardState(["The old map", "A letter"])));
    });
    await page.goto("/views/devices/?device=info-board-test");

    const image = () => countPixels(page, [0.3, 0], [1, 1], "handout");
    const listText = () => countPixels(page, [0, 0], [0.3, 0.5], "text");
    const handoutText = () => countPixels(page, [0.32, 0], [1, 1], "text");

    await test.step("by listing the titles", async () => {
      await expect.poll(listText, { timeout: 15000 }).toBeGreaterThan(50);
      expect(await image()).toBe(0);
    });

    await test.step("by showing a handout with its image and text", async () => {
      screen!.send(
        boardState(["The old map", "A letter"], {
          title: "A letter",
          // Far more than fits, which must be cut off rather than break the board
          text: "Meet me at the well at midnight.\n".repeat(600),
          image: "/assets/test-handout.png",
        }),
      );
      await expect.poll(image, { timeout: 15000 }).toBeGreaterThan(5000);
      await expect.poll(handoutText, { timeout: 15000 }).toBeGreaterThan(200);
      await page.screenshot({ path: test.info().outputPath("info-board.png") });
    });

    await test.step("by taking it away again", async () => {
      screen!.send(boardState(["The old map"]));
      await expect.poll(image, { timeout: 15000 }).toBe(0);
    });
  });

  test("does not scroll a handout that is only an image", async ({ page }) => {
    test.setTimeout(60000);
    await login(page, User.createAdmin());

    const png = await page.evaluate((color) => {
      const canvas = document.createElement("canvas");
      canvas.width = canvas.height = 64;
      const context = canvas.getContext("2d")!;
      context.fillStyle = `rgb(${color.join(",")})`;
      context.fillRect(0, 0, 64, 64);

      return canvas.toDataURL().split(",")[1];
    }, HANDOUT_COLOR);
    await page.route("**/assets/test-handout.png", (route) =>
      route.fulfill({
        body: Buffer.from(png, "base64"),
        contentType: "image/png",
        headers: { "Access-Control-Allow-Origin": "*" },
      }),
    );
    await page.routeWebSocket("**/api/v1/screen/**", (socket) => {
      const handout = { title: "A map", text: "", image: "/assets/test-handout.png" };
      socket.onMessage(() => socket.send(boardState(["A map"], handout)));
    });
    await page.goto("/views/devices/?device=info-board-test");
    await expect
      .poll(() => countPixels(page, [0.3, 0], [1, 1], "handout"), { timeout: 15000 })
      .toBeGreaterThan(5000);

    const { width, height } = page.viewportSize()!;
    const shown = async () => (await page.screenshot()).toString("base64");
    const before = await shown();
    await page.mouse.move(width * 0.6, height * 0.5);
    await page.mouse.wheel(0, 600);
    // Nothing should happen, so there is nothing to wait for but time
    await page.waitForTimeout(500);
    expect(await shown()).toBe(before);
  });

  test("scrolls a handout that is longer than the screen", async ({ page }) => {
    test.setTimeout(60000);
    await login(page, User.createAdmin());

    const text = Array.from({ length: 300 }, (_, i) => `Line ${i + 1} of the old letter.`).join("\n");
    await page.routeWebSocket("**/api/v1/screen/**", (socket) => {
      socket.onMessage(() => socket.send(boardState(["A letter"], { title: "A letter", text, image: "" })));
    });
    await page.goto("/views/devices/?device=info-board-test");
    await expect
      .poll(() => countPixels(page, [0.32, 0], [1, 1], "text"), { timeout: 15000 })
      .toBeGreaterThan(200);

    const { width, height } = page.viewportSize()!;
    // Below the title, which stays where it is
    const clip = { x: width * 0.4, y: height * 0.25, width: width * 0.4, height: height * 0.6 };
    const shown = async () => (await page.screenshot({ clip })).toString("base64");
    const top = await shown();

    await test.step("with the wheel", async () => {
      await page.mouse.move(width * 0.6, height * 0.5);
      await page.mouse.wheel(0, 600);
      await expect.poll(shown, SLOW).not.toBe(top);
      await page.mouse.wheel(0, -10000);
      await expect.poll(shown, SLOW).toBe(top);
    });

    await test.step("by dragging", async () => {
      await page.mouse.down();
      await page.mouse.move(width * 0.6, height * 0.25, { steps: 5 });
      await page.mouse.up();
      await expect.poll(shown, SLOW).not.toBe(top);
    });
  });

  test("scrolls a handout by touch, unless the screen's touch is off", async ({ browser, request }) => {
    test.setTimeout(90000);
    const token = await apiLogin(request, User.createAdmin());
    const text = Array.from({ length: 300 }, (_, i) => `Line ${i + 1} of the old letter.`).join("\n");
    let touch = TOUCH_VIEW;
    let screen: WebSocketRoute | undefined;
    const state = () => boardState(["A letter"], { title: "A letter", text, image: "" }, touch);
    const page = await pairTouchScreen(browser, request, token, `info-board-${crypto.randomUUID()}`, {
      beforePairing: (opened) =>
        opened.routeWebSocket("**/api/v1/screen/**", (socket) => {
          screen = socket;
          socket.onMessage(() => socket.send(state()));
        }),
    });
    await expect
      .poll(() => countPixels(page, [0.32, 0], [1, 1], "text"), { timeout: 15000 })
      .toBeGreaterThan(200);

    const clip = { x: 512, y: 180, width: 512, height: 430 };
    const shown = async () => (await page.screenshot({ clip })).toString("base64");
    const finger = await fingers(page);
    const top = await shown();
    await finger.drag([770, 500], [770, 200]);
    await expect.poll(shown, SLOW).not.toBe(top);

    await test.step("keeping its place when touch is taken away", async () => {
      const scrolled = await shown();
      touch = TOUCH_NONE;
      screen!.send(state());
      await page.waitForTimeout(500);
      await finger.drag([770, 500], [770, 200]);
      await page.waitForTimeout(500);
      expect(await shown()).toBe(scrolled);
    });

    await page.context().close();
  });
});
