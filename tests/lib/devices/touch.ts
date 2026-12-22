import { type Page } from "@playwright/test";

type Point = [number, number];

/** The fingers on a touch screen. Chromium only: it goes through the DevTools protocol. */
export async function fingers(page: Page) {
  const session = await page.context().newCDPSession(page);
  const send = (type: "touchStart" | "touchMove" | "touchEnd" | "touchCancel", points: Point[]) =>
    session.send("Input.dispatchTouchEvent", {
      type,
      touchPoints: points.map(([x, y], id) => ({ x, y, id })),
    });

  return {
    down: (...points: Point[]) => send("touchStart", points),
    move: (...points: Point[]) => send("touchMove", points),
    up: () => send("touchEnd", []),
    /** The system takes the touch away. */
    cancel: () => send("touchCancel", []),
    /** One finger from the one point to the other. */
    async drag(from: Point, to: Point, steps = 8) {
      await send("touchStart", [from]);
      for (let i = 1; i <= steps; i++) {
        await send("touchMove", [
          [from[0] + ((to[0] - from[0]) * i) / steps, from[1] + ((to[1] - from[1]) * i) / steps],
        ]);
      }
      await send("touchEnd", []);
    },
  };
}
