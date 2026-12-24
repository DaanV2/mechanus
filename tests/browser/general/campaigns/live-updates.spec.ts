import type { WebSocketRoute } from "@playwright/test";
import type { Actor } from "../../../lib/api/actor";
import { Campaign } from "../../../lib/api/campaigns";
import { callRPC } from "../../../lib/api/client";
import { Journal } from "../../../lib/api/journal";
import { confirm, countConnections, followed, onConnect, readAfterChange, setVisible } from "../../../lib/api/pages";
import { expect, test } from "../../../lib/fixtures";
import { login } from "../../../lib/users/login";

const JOURNAL = "campaigns.v1.JournalService";
const REFRESH = "**/users.v1.LoginService/Refresh";
const TOKEN_EXPIRED = { code: 1008, reason: "token expired" };

/** Connects the page to the server, and tells when the server answered: the page follows its topics then */
function followThrough(socket: WebSocketRoute, answered: () => void) {
  const server = socket.connectToServer();
  server.onMessage((message) => {
    socket.send(message);
    answered();
  });
}

// The journal page of a player, while the GM changes the journal elsewhere. That of the scene is in
// browsers/chromium/battlemap.spec.ts, with the other tests that change the scene being played
test.describe("an open journal page", { tag: ["@campaigns"] }, () => {
  let gm: Actor;
  let campaign: Campaign;
  let player: Actor;

  const journalPage = () => `/campaigns/journal/?id=${campaign.id}`;

  const createEntry = async (title: string, hidden = false) =>
    (await Journal.createEntry(gm, campaign.id, title, { hidden })).id;

  const setHidden = (id: string, hidden: boolean) => gm.call(`${JOURNAL}/SetEntryHidden`, { id, hidden });

  test.beforeEach(async ({ page, admin, newActor }) => {
    gm = admin;
    campaign = await Campaign.create(gm);
    player = await newActor();
    await Campaign.addPlayer(gm, campaign.id, player.name);
    await login(page, player);
  });

  test("shows what others change, without a reload", async ({ page }) => {
    const id = await createEntry("The old map");
    const secret = await createEntry("The traitor", true);
    const follows = followed(page);
    await page.goto(journalPage());
    await follows;
    const map = page.getByRole("article", { name: "The old map" });
    const note = map.getByRole("textbox", { name: "New note on The old map" });
    await note.fill("Check the well");

    await test.step("an entry that is revealed", async () => {
      await setHidden(secret, false);
      await expect(page.getByRole("article", { name: "The traitor" })).toBeVisible();
    });

    await test.step("a note somebody else shares", async () => {
      await gm.call(`${JOURNAL}/CreateNote`, { entryId: id, text: "It shows a well", shared: true });
      await expect(map.getByRole("list", { name: "Notes on The old map" })).toContainText("It shows a well");
    });

    await test.step("an entry that is hidden", async () => {
      await setHidden(secret, true);
      await expect(page.getByRole("article", { name: "The traitor" })).toHaveCount(0);
    });

    await test.step("what the player is typing stays", async () => {
      await expect(note).toHaveValue("Check the well");
    });
  });

  test("is emptied when the player is removed from the campaign, and stops following", async ({ page }) => {
    await createEntry("The old map");
    const connections = countConnections(page);
    const follows = followed(page);
    await page.goto(journalPage());
    await follows;
    await expect(page.getByRole("article")).toHaveCount(1);

    const userId = await gm.userId(player.name);
    await gm.call("campaigns.v1.CampaignService/RemovePlayer", { campaignId: campaign.id, userId });

    await expect(page.getByRole("article")).toHaveCount(0);
    await expect(page.locator(".error-message").first()).toBeVisible();
    // Longer than it takes to connect again
    await page.waitForTimeout(1500);
    expect(connections()).toBe(1);
  });

  test("shows what changed while the connection was gone", async ({ page }) => {
    const secret = await createEntry("The traitor", true);
    await createEntry("The old map");
    await onConnect(page, (socket, count) => {
      if (count > 1) return socket.connectToServer();
      socket.onMessage(async () => {
        confirm(socket);
        await setHidden(secret, false);
        await socket.close();
      });
    });
    await page.goto(journalPage());

    await expect(page.getByRole("article", { name: "The traitor" })).toBeVisible();
  });

  test("goes on with a new token when the old one is no longer accepted", async ({ page }) => {
    const secret = await createEntry("The traitor", true);
    let refreshed = false;
    await page.route(REFRESH, (route) => {
      refreshed = true;

      return route.continue();
    });
    const followsAgain = new Promise<void>((resolve) => {
      void onConnect(page, (socket, count) => {
        if (count === 1) return void socket.close(TOKEN_EXPIRED);
        followThrough(socket, resolve);
      });
    });
    await page.goto(journalPage());
    await followsAgain;
    expect(refreshed).toBe(true);

    await setHidden(secret, false);
    await expect(page.getByRole("article", { name: "The traitor" })).toBeVisible();
  });

  test.describe("when the server can't be reached for a new token", () => {
    test.use({ allowedErrors: /could not refresh the session/ });

    test("tries again", async ({ page }) => {
      const secret = await createEntry("The traitor", true);
      let refreshes = 0;
      await page.route(REFRESH, (route) => {
        refreshes++;

        return route.abort();
      });
      const followsAgain = new Promise<void>((resolve) => {
        void onConnect(page, (socket, count) => {
          if (count === 1) return void socket.close(TOKEN_EXPIRED);
          followThrough(socket, resolve);
        });
      });
      await page.goto(journalPage());
      await followsAgain;
      expect(refreshes).toBe(1);

      await setHidden(secret, false);
      await expect(page.getByRole("article", { name: "The traitor" })).toBeVisible();
    });
  });

  test.describe("when the session is over", () => {
    // The browser logs a refused WebSocket itself, each in its own words
    test.use({ allowedErrors: /could not refresh the session|websocket|can.t establish a connection/i });

    test("is emptied and stops following", async ({ page, request, context }) => {
      await createEntry("The old map");
      const connections = countConnections(page);
      const follows = followed(page);
      await page.goto(journalPage());
      await follows;
      await expect(page.getByRole("article")).toHaveCount(1);

      const cookie = (await context.cookies()).find(({ name }) => name === "refresh-token")!;
      await setVisible(page, false);
      await callRPC(request, "users.v1.LoginService/Logout", { token: decodeURIComponent(cookie.value) });
      await setVisible(page, true);

      await expect(page.getByRole("article")).toHaveCount(0);
      // Longer than it takes to connect again
      await page.waitForTimeout(1500);
      expect(connections()).toBe(2);
    });
  });

  test("follows nothing while its tab is hidden, and catches up when it is shown", async ({ page }) => {
    const secret = await createEntry("The traitor", true);
    const follows = followed(page);
    const reread = readAfterChange(page, /JournalService\/List$/);
    await page.goto(journalPage());
    await follows;
    await createEntry("The old map");
    // The entry can show from an earlier read. One still going on would show what is revealed below
    await reread;
    await expect(page.getByRole("article")).toHaveCount(1);

    await setVisible(page, false);
    await setHidden(secret, false);
    await page.waitForTimeout(1500);
    await expect(page.getByRole("article")).toHaveCount(1);

    await setVisible(page, true);
    await expect(page.getByRole("article")).toHaveCount(2);
  });
});
