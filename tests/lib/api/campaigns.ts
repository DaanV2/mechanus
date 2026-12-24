import type { Actor } from "./actor";

const SERVICE = "campaigns.v1.CampaignService";

export interface Campaign {
  id: string;
  name: string;
  members?: { id: string; name: string }[];
}

export namespace Campaign {
  export function randomName(): string {
    return "campaign-" + crypto.randomUUID();
  }

  /**
   * Creates a campaign as the actor, who becomes a member of it
   */
  export async function create(actor: Actor, name: string = randomName()): Promise<Campaign> {
    const { campaign } = await actor.call<{ campaign: Campaign }>(`${SERVICE}/Create`, { name });

    return campaign;
  }

  /**
   * Makes a new campaign the one being played, as the actor (a GM or admin). Scenes can only be activated while a
   * campaign is selected.
   */
  export async function play(actor: Actor): Promise<Campaign> {
    const campaign = await create(actor);
    await actor.call("scenes.v1.SceneService/SwitchCampaign", { campaignId: campaign.id });

    return campaign;
  }

  /**
   * Adds the existing user with the given username to the campaign, as the actor (the owner or an admin)
   */
  export async function addPlayer(actor: Actor, campaignId: string, username: string): Promise<void> {
    await actor.call(`${SERVICE}/AddPlayer`, { campaignId, username });
  }
}
