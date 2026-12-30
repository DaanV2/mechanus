import { expect } from "@playwright/test";
import { Campaign } from "../../lib/api/campaigns";
import { Character } from "../../lib/api/characters";
import { Given, Then, When, type ActorName, type World } from "./fixtures";

const SERVICE = "campaigns.v1.CharacterService";

/** Whether the server says the actor may change the character */
async function canManage(world: World, name: ActorName): Promise<boolean> {
  const actor = await world.actor(name);
  const { character } = await actor.call<{ character: { canManage?: boolean } }>(`${SERVICE}/Get`, {
    id: world.characterId,
  });

  return character.canManage ?? false;
}

Given("the member has a character", async ({ world }) => {
  const member = await world.actor("member");
  world.characterId = (await Character.create(member, world.campaignId, "Aragorn")).id;
});

When("the {word} tries to read the character", async ({ world }, name: ActorName) => {
  const actor = await world.actor(name);
  world.response = await actor.send(`${SERVICE}/Get`, { id: world.characterId });
});

When("the owner adds the member to the campaign again", async ({ world }) => {
  const member = await world.actor("member");
  await Campaign.addPlayer(await world.actor("owner"), world.campaignId, member.name);
});

Then("the {word} can manage the character", async ({ world }, name: ActorName) => {
  expect(await canManage(world, name)).toBe(true);
});

Then("the {word} can't manage the character", async ({ world }, name: ActorName) => {
  expect(await canManage(world, name)).toBe(false);
});

Then(
  /^the character (is|is not) listed among the own characters of the (\w+)$/,
  async ({ world }, listed: string, name: ActorName) => {
    const actor = await world.actor(name);
    const { characters = [] } = await actor.call<{ characters?: { id: string }[] }>(`${SERVICE}/List`, { own: true });

    expect(characters.some((character) => character.id === world.characterId)).toBe(listed === "is");
  },
);
