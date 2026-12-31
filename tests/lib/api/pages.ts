import type { Page, Request, WebSocketRoute } from "@playwright/test";

const PATH = "/api/v1/pages/";
const CONNECTIONS = `**${PATH}*`;

// Just enough protobuf for the messages of pages/v1: a field with a message of less than 128 bytes in it
const field = (number: number, ...value: number[]) => [(number << 3) | 2, value.length, ...value];

const REFUSALS = ["unspecified", "invalid_argument", "not_found", "permission_denied"];
const FOLLOWING = 1;
const REFUSED = 2;
const CHANGED = 3;

/** The field number of the message in a ServerMessage */
const kind = (payload: string | Buffer) => Buffer.from(payload)[0] >> 3;

export type Topic = "scene" | "messages" | { journal: string };

/** Asks the server to follow the topic, without a browser. Returns `following`, or why it was refused */
export async function follow(baseURL: string, token: string, topic: Topic): Promise<string> {
  const url = baseURL.replace(/^http/, "ws") + PATH + "test";
  const socket = new WebSocket(url, ["mechanus.v1", `mechanus.bearer.${token}`]);
  socket.binaryType = "arraybuffer";
  // ClientMessage{follow: Follow{topics: [Topic{scene: {}}]}}, Topic{messages: {}} or Topic{journal: {campaign_id}}
  const wanted =
    typeof topic === "string" ? field(topic === "scene" ? 1 : 3) : field(2, ...field(1, ...Buffer.from(topic.journal)));

  try {
    return await new Promise<string>((resolve, reject) => {
      socket.onopen = () => socket.send(new Uint8Array(field(1, ...field(1, ...wanted))));
      socket.onmessage = ({ data }) => {
        const answer = Buffer.from(data as ArrayBuffer);
        if (kind(answer) === FOLLOWING) resolve("following");
        else if (kind(answer) === REFUSED) resolve(REFUSALS[answer[3]]); // Refused{code}, its first field
        else reject(new Error(`unexpected message ${answer.toString("hex")}`));
      };
      socket.onclose = ({ code, reason }) => reject(new Error(`closed without an answer: ${code} ${reason}`));
    });
  } finally {
    socket.close();
  }
}

/** Waits until the page follows changes: what the test changes next is told to it. Call it before the page connects */
export function followed(page: Page): Promise<void> {
  return new Promise((resolve) => {
    page.on("websocket", (socket) => {
      if (!socket.url().includes(PATH)) return;
      socket.on("framereceived", ({ payload }) => {
        if (kind(payload) === FOLLOWING) resolve();
      });
    });
  });
}

/**
 * Waits until the page has done a read it started after being told about a change, so that none for that change is still
 * going on. `read` matches the URL of the request. Call it before the page connects
 */
export function readAfterChange(page: Page, read: RegExp): Promise<void> {
  return new Promise((resolve) => {
    let told = false;
    const reads = new Set<Request>();
    page.on("websocket", (socket) => {
      if (!socket.url().includes(PATH)) return;
      socket.on("framereceived", ({ payload }) => {
        if (kind(payload) === CHANGED) told = true;
      });
    });
    page.on("request", (request) => {
      if (told && read.test(request.url())) reads.add(request);
    });
    page.on("requestfinished", (request) => {
      if (reads.has(request)) resolve();
    });
  });
}

/** Counts the connections the page made to follow changes. Call it before the page connects */
export function countConnections(page: Page): () => number {
  const urls = new Set<string>(); // Each has its own ID in it, Firefox reports a refused one twice
  page.on("websocket", (socket) => {
    if (socket.url().includes(PATH)) urls.add(socket.url());
  });

  return () => urls.size;
}

/** Lets the test decide about every connection of the page, counted from 1. Those it does nothing with stay silent */
export async function onConnect(page: Page, handle: (socket: WebSocketRoute, count: number) => void): Promise<void> {
  let count = 0;
  await page.routeWebSocket(CONNECTIONS, (socket) => handle(socket, ++count));
}

/** Answers as the server does when the page may follow its topics */
export const confirm = (socket: WebSocketRoute) => socket.send(Buffer.from(field(FOLLOWING)));

/** Pretends the tab is hidden or shown again, which Playwright can't do for real */
export async function setVisible(page: Page, visible: boolean): Promise<void> {
  await page.evaluate((state) => {
    Object.defineProperty(document, "visibilityState", { configurable: true, get: () => state });
    document.dispatchEvent(new Event("visibilitychange"));
  }, visible ? "visible" : "hidden");
}
