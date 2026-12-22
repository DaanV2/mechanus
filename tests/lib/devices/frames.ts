import { type Page } from "@playwright/test";

// The field numbers of the messages in ClientMessage and ServerMessage, as they are on the wire
const SENT: Record<number, string> = { 0x1a: "ping", 0x22: "move", 0x2a: "camera", 0x3a: "measure" };
const RECEIVED: Record<number, string> = { 0x32: "ping", 0x6a: "measure" };

/** The first field of the message inside the list a frame holds. */
function tag(payload: string | Buffer): number {
  const bytes = Buffer.from(payload);
  let i = 1;
  while (bytes[i] & 0x80) i++;

  return bytes[i + 1];
}

/** Records the play actions a page sends and the pings and rulers it gets. Call it before the screen connects. */
export function watchFrames(page: Page) {
  const frames = {
    sent: [] as string[],
    received: [] as string[],
    clear() {
      frames.sent.length = 0;
      frames.received.length = 0;
    },
  };
  page.on("websocket", (socket) => {
    socket.on("framesent", ({ payload }) => {
      const name = SENT[tag(payload)];
      if (name) frames.sent.push(name);
    });
    socket.on("framereceived", ({ payload }) => {
      const name = RECEIVED[tag(payload)];
      if (name) frames.received.push(name);
    });
  });

  return frames;
}
