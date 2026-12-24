import type { Actor } from "./actor";

export interface Character {
  id: string;
}

export namespace Character {
  /** Creates a character of the actor in the campaign */
  export async function create(actor: Actor, campaignId: string, name: string): Promise<Character> {
    const { character } = await actor.call<{ character: Character }>("campaigns.v1.CharacterService/Create", {
      campaignId,
      name,
    });

    return character;
  }
}
