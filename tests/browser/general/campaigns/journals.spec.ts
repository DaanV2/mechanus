import { expect, test } from "../../../lib/fixtures";
import { Campaign } from "../../../lib/api/campaigns";
import { callRPC, createUserAndLogin, login as apiLogin } from "../../../lib/api/client";
import { User } from "../../../lib/users/create";
import { login } from "../../../lib/users/login";

test.describe("journals page", { tag: ["@campaigns"] }, () => {
  test("lists the character journals of a campaign", async ({ page, request }) => {
    const gmToken = await apiLogin(request, User.createAdmin());
    const campaign = await Campaign.create(request, gmToken);
    const player = User.createRandom();
    const playerToken = await createUserAndLogin(request, player);
    await Campaign.addPlayer(request, gmToken, campaign.id, player.name);

    const rpc = <T>(method: string, body: object, token: string) =>
      callRPC<T>(request, `campaigns.v1.${method}`, body, token);
    await rpc("CharacterService/Create", { campaignId: campaign.id, name: "Mira" }, playerToken);
    const { entry } = await rpc<{ entry: { id: string } }>(
      "JournalService/CreateEntry",
      { campaignId: campaign.id, title: "The old map" },
      gmToken,
    );
    await rpc(
      "JournalService/CreateEntry",
      { campaignId: campaign.id, title: "The quiet inn" },
      gmToken,
    );

    await login(page, player);
    await page.goto(`/journals/?id=${campaign.id}`);
    const journals = page.getByRole("list", { name: "Journals" });
    await expect(journals.getByRole("link", { name: /Campaign journal/ })).toContainText(
      "2 entries",
    );
    await expect(page.getByText("No character has notes you can see yet.")).toBeVisible();

    // The open page follows the new note
    await rpc("JournalService/CreateNote", { entryId: entry.id, text: "Check the well" }, playerToken);
    const mira = journals.getByRole("link", { name: /Mira/ });
    await expect(mira).toContainText("1 note");

    await mira.click();
    await expect(page.getByRole("heading", { name: "Journal of Mira" })).toBeVisible();
    await expect(page.getByRole("article")).toHaveCount(1);
    await expect(page.getByRole("list", { name: "Notes on The old map" })).toContainText(
      "Check the well",
    );
    await expect(page.getByRole("textbox", { name: /New note/ })).toHaveCount(0);

    await page.getByRole("link", { name: "Back to the journals" }).click();
    await expect(mira).toBeVisible();
  });
});
