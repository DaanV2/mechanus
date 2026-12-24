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
    await expect(page.getByRole("textbox", { name: /New note/ })).toHaveCount(0);

    await page.getByRole("link", { name: "Back to the journals" }).click();
    await expect(mira).toContainText("1 note");

    // The browser's back button returns to the picked campaign too
    await mira.click();
    await expect(page.getByRole("heading", { name: "Journal of Mira" })).toBeVisible();
    await page.goBack();
    await expect(page.getByRole("combobox", { name: "Campaign" })).toHaveValue(campaign.id);
    await expect(mira).toBeVisible();
  });
});
