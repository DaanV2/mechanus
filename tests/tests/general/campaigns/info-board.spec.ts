import { expect, test } from "../../lib/fixtures";
import { Campaign } from "../../lib/api/campaigns";
import { callRPC, login as apiLogin } from "../../lib/api/client";
import { User } from "../../lib/users/create";
import { login } from "../../lib/users/login";

test.describe("info board controls on the journal", { tag: ["@campaigns", "@infoboard"] }, () => {
  test("a GM shows an entry on the info board and clears it", async ({ page, request }) => {
    const gm = User.createAdmin();
    const token = await apiLogin(request, gm);
    const campaign = await Campaign.create(request, token);
    for (const [title, hidden] of [
      ["The old map", false],
      ["The traitor", true],
    ]) {
      await callRPC(request, "campaigns.v1.JournalService/CreateEntry", { campaignId: campaign.id, title, hidden }, token);
    }

    // The active scene is shared between the tests and its file can't name this campaign, so the scene service
    // is mocked: what it does with the call is covered by the server's component tests
    let handout: string[] = [];
    const asked: string[] = [];
    const active = () => ({ infoBoard: { campaignId: campaign.id, handoutId: handout } });
    await page.route("**/scenes.v1.SceneService/GetActive", (route) => route.fulfill({ json: { active: active() } }));
    await page.route("**/scenes.v1.SceneService/SetHandout", (route) => {
      const entryId: string = route.request().postDataJSON().entryId ?? "";
      asked.push(entryId);
      handout = entryId ? [entryId] : [];

      return route.fulfill({ json: { active: active() } });
    });

    await login(page, gm);
    await page.goto(`/campaigns/journal/?id=${campaign.id}`);
    const map = page.getByRole("article", { name: "The old map" });
    const traitor = page.getByRole("article", { name: "The traitor" });
    const clear = page.getByRole("button", { name: "Clear info board" });

    await expect(map).toContainText("Entry ID:");
    await expect(traitor.getByRole("button", { name: "Show on info board" })).toHaveCount(0);
    await expect(clear).toHaveCount(0);

    await map.getByRole("button", { name: "Show on info board" }).click();
    await expect(map).toContainText("On the info board");
    const id = await map.locator("code").textContent();
    expect(asked).toEqual([id]);

    await clear.click();
    await expect(map).not.toContainText("On the info board");
    await expect(clear).toHaveCount(0);
    expect(asked).toEqual([id, ""]);
  });
});
