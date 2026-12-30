import { expect, test } from "../../../lib/fixtures";
import { Campaign } from "../../../lib/api/campaigns";
import { Character } from "../../../lib/api/characters";
import { Journal } from "../../../lib/api/journal";
import { login } from "../../../lib/users/login";

test.describe("journals page", { tag: ["@campaigns"] }, () => {
  test("lists the character journals of a campaign", async ({ page, admin, newActor }) => {
    const campaign = await Campaign.create(admin);
    const player = await newActor();
    await Campaign.addPlayer(admin, campaign.id, player.name);

    await Character.create(player, campaign.id, "Mira");
    const entry = await Journal.createEntry(admin, campaign.id, "The old map");
    await Journal.createEntry(admin, campaign.id, "The quiet inn");

    // With more than one campaign none is picked for the player
    const second = await Campaign.create(admin);
    await Campaign.addPlayer(admin, second.id, player.name);

    await login(page, player);
    await page.goto("/journals/");
    await page.getByRole("combobox", { name: "Campaign" }).selectOption(campaign.id);
    const journals = page.getByRole("list", { name: "Journals" });
    await expect(journals.getByRole("link", { name: /Campaign journal/ })).toContainText(
      "2 entries",
    );
    await expect(page.getByText("No character has notes you can see yet.")).toBeVisible();

    // The open page follows the new note
    const createNote = "campaigns.v1.JournalService/CreateNote";
    await player.call(createNote, { entryId: entry.id, text: "Check the well" });
    // A note of someone else is not part of the journal
    await admin.call(createNote, { entryId: entry.id, text: "The GM was here", shared: true });
    const mira = journals.getByRole("link", { name: /Mira/ });
    await expect(mira).toContainText("1 note");

    await mira.click();
    await expect(page.getByRole("heading", { name: "Journal of Mira" })).toBeVisible();
    await expect(page.getByRole("article")).toHaveCount(1);
    await expect(page.getByRole("list", { name: "Notes on The old map" })).toContainText(
      "Check the well",
    );
    await expect(page.getByRole("article")).not.toContainText("The GM was here");

    await page.getByRole("link", { name: "Back to the journals" }).click();
    await expect(mira).toContainText("1 note");

    // The browser's back button returns to the picked campaign too
    await mira.click();
    await expect(page.getByRole("heading", { name: "Journal of Mira" })).toBeVisible();
    await page.goBack();
    await expect(page.getByRole("combobox", { name: "Campaign" })).toHaveValue(campaign.id);
    await expect(mira).toBeVisible();
  });

  test("only the player of a character adds notes on its journal", async ({ openPage, page, newActor }) => {
    const owner = await newActor();
    const player = await newActor();
    const campaign = await Campaign.create(owner);
    await Campaign.addPlayer(owner, campaign.id, player.name);
    const character = await Character.create(player, campaign.id, "Mira");
    const gm = await newActor({ roles: ["gm"] });
    const entry = await Journal.createEntry(gm, campaign.id, "The old map");
    await player.call("campaigns.v1.JournalService/CreateNote", { entryId: entry.id, text: "Check the well", shared: true });
    const url = `/journals/character/?campaign=${campaign.id}&id=${character.id}`;

    await login(page, player);
    await page.goto(url);
    const notes = page.getByRole("list", { name: "Notes on The old map" });
    await page.getByRole("textbox", { name: "New note on The old map" }).fill("The well is dry");
    await page.getByRole("button", { name: "Add note" }).click();
    await expect(notes).toContainText("The well is dry");
    await expect(notes.getByRole("listitem").filter({ hasText: "The well is dry" })).toContainText("Private");

    await test.step("and it is on the campaign journal too", async () => {
      await page.goto(`/campaigns/journal/?id=${campaign.id}`);
      await expect(notes).toContainText("The well is dry");
    });

    await test.step("while another member is offered no form", async () => {
      const other = await openPage();
      await login(other, owner);
      await other.goto(url);
      await expect(other.getByRole("list", { name: "Notes on The old map" })).toContainText("Check the well");
      await expect(other.getByRole("textbox", { name: /New note/ })).toHaveCount(0);
    });
  });
});
