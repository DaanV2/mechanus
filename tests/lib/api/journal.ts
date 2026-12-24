import type { Actor } from "./actor";

export interface JournalEntry {
  id: string;
}

export namespace Journal {
  /** Adds an entry to the journal of the campaign, as the actor (a GM of it) */
  export async function createEntry(
    actor: Actor,
    campaignId: string,
    title: string,
    { hidden = false }: { hidden?: boolean } = {},
  ): Promise<JournalEntry> {
    const { entry } = await actor.call<{ entry: JournalEntry }>("campaigns.v1.JournalService/CreateEntry", {
      campaignId,
      title,
      hidden,
    });

    return entry;
  }
}
