import type { APIRequestContext } from "@playwright/test";
import { Campaign } from "../../../lib/api/campaigns";
import { callRPC, createUserAndLogin, login as apiLogin } from "../../../lib/api/client";
import { endStream, onSubscribe, setVisible, subscribed } from "../../../lib/api/updates";
import { expect, test } from "../../../lib/fixtures";
import { User } from "../../../lib/users/create";
import { login } from "../../../lib/users/login";

const JOURNAL = "campaigns.v1.JournalService";

// The journal page of a player, while the GM changes the journal elsewhere. That of the scene is in
// browsers/chromium/battlemap.spec.ts, with the other tests that change the scene being played
test.describe("an open journal page", { tag: ["@campaigns"] }, () => {
  let gm = "";
  let campaign: Campaign;
  let player: User;

  const journalPage = () => `/campaigns/journal/?id=${campaign.id}`;

  async function createEntry(request: APIRequestContext, title: string, hidden = false): Promise<string> {
    const { entry } = await callRPC<{ entry: { id: string } }>(
      request,
      `${JOURNAL}/CreateEntry`,
      { campaignId: campaign.id, title, hidden },
      gm,
    );

    return entry.id;
  }

  const setHidden = (request: APIRequestContext, id: string, hidden: boolean) =>
    callRPC(request, `${JOURNAL}/SetEntryHidden`, { id, hidden }, gm);

  test.beforeEach(async ({ request, page }) => {
    gm = await apiLogin(request, User.createAdmin());
    campaign = await Campaign.create(request, gm);
    player = User.createRandom();
    await createUserAndLogin(request, player);
    await Campaign.addPlayer(request, gm, campaign.id, player.name);
    await login(page, player);
  });

  test("shows what others change, without a reload", async ({ page, request }) => {
    const id = await createEntry(request, "The old map");
    const secret = await createEntry(request, "The traitor", true);
    const follows = subscribed(page);
    await page.goto(journalPage());
    await follows;
    const map = page.getByRole("article", { name: "The old map" });
    const note = map.getByRole("textbox", { name: "New note on The old map" });
    await note.fill("Check the well");

    await test.step("an entry that is revealed", async () => {
      await setHidden(request, secret, false);
      await expect(page.getByRole("article", { name: "The traitor" })).toBeVisible();
    });

    await test.step("a note somebody else shares", async () => {
      await callRPC(request, `${JOURNAL}/CreateNote`, { entryId: id, text: "It shows a well", shared: true }, gm);
      await expect(map.getByRole("list", { name: "Notes on The old map" })).toContainText("It shows a well");
    });

    await test.step("an entry that is hidden", async () => {
      await setHidden(request, secret, true);
      await expect(page.getByRole("article", { name: "The traitor" })).toHaveCount(0);
    });

    await test.step("what the player is typing stays", async () => {
      await expect(note).toHaveValue("Check the well");
    });
  });

  test("is emptied when the player is removed from the campaign, and stops following", async ({ page, request }) => {
    await createEntry(request, "The old map");
    let subscriptions = 0;
    await onSubscribe(page, (route, count) => {
      subscriptions = count;

      return route.continue();
    });
    const follows = subscribed(page);
    await page.goto(journalPage());
    await follows;
    await expect(page.getByRole("article")).toHaveCount(1);

    const { users } = await callRPC<{ users: { id: string; name: string }[] }>(
      request,
      "users.v1.UserService/List",
      {},
      gm,
    );
    const userId = users.find((user) => user.name === player.name)!.id;
    await callRPC(request, "campaigns.v1.CampaignService/RemovePlayer", { campaignId: campaign.id, userId }, gm);

    await expect(page.getByRole("article")).toHaveCount(0);
    await expect(page.locator(".error-message").first()).toBeVisible();
    // Once to follow, once to hear that it may not: longer than it takes to try again
    await page.waitForTimeout(1500);
    expect(subscriptions).toBe(2);
  });

  test("shows what changed while the connection was gone", async ({ page, request }) => {
    const secret = await createEntry(request, "The traitor", true);
    await createEntry(request, "The old map");
    await onSubscribe(page, async (route, count) => {
      if (count > 1) return route.continue();
      await endStream(route);
      await setHidden(request, secret, false);
    });
    await page.goto(journalPage());

    await expect(page.getByRole("article", { name: "The traitor" })).toBeVisible();
  });

  test("goes on with a new token when the old one is no longer accepted", async ({ page, request }) => {
    const secret = await createEntry(request, "The traitor", true);
    await onSubscribe(page, (route, count) => (count > 1 ? route.continue() : endStream(route, "unauthenticated")));
    const refreshed = page.waitForRequest((sent) => sent.url().endsWith("users.v1.LoginService/Refresh"));
    await page.goto(journalPage());
    await refreshed;

    await setHidden(request, secret, false);
    await expect(page.getByRole("article", { name: "The traitor" })).toBeVisible();
  });

  test.describe("when the server can't be reached for a new token", () => {
    test.use({ allowedErrors: /could not refresh the session/ });

    test("tries again", async ({ page, request }) => {
      const secret = await createEntry(request, "The traitor", true);
      let refreshes = 0;
      await page.route("**/users.v1.LoginService/Refresh", (route) => {
        refreshes++;

        return refreshes > 1 ? route.continue() : route.abort();
      });
      // Refused until the page got a new token
      let followed = () => {};
      const follows = new Promise<void>((resolve) => (followed = resolve));
      await onSubscribe(page, async (route) => {
        if (refreshes < 2) return endStream(route, "unauthenticated");
        await route.continue();
        followed();
      });
      await page.goto(journalPage());
      await follows;

      await setHidden(request, secret, false);
      await expect(page.getByRole("article", { name: "The traitor" })).toBeVisible();
    });
  });

  test("follows nothing while its tab is hidden, and catches up when it is shown", async ({ page, request }) => {
    const secret = await createEntry(request, "The traitor", true);
    const follows = subscribed(page);
    await page.goto(journalPage());
    await follows;
    await createEntry(request, "The old map");
    await expect(page.getByRole("article")).toHaveCount(1);

    await setVisible(page, false);
    await setHidden(request, secret, false);
    await page.waitForTimeout(1500);
    await expect(page.getByRole("article")).toHaveCount(1);

    await setVisible(page, true);
    await expect(page.getByRole("article")).toHaveCount(2);
  });
});
