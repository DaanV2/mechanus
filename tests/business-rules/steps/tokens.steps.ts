import { Character } from "../../lib/api/characters";
import { Given, When, type ActorName } from "./fixtures";

const CHARACTERS = "campaigns.v1.CharacterService";

Given("the member has a character", async ({ world }) => {
  const member = await world.actor("member");
  world.characterId = (await Character.create(member, world.campaignId, "Aragorn")).id;
});

When("the {word} tries to change the token of the character", async ({ world }, name: ActorName) => {
  const actor = await world.actor(name);
  // Without looks, so it takes no image
  const body = { id: world.characterId, looks: [] };
  world.response = await actor.send(`${CHARACTERS}/SetToken`, body);
});

When("the {word} tries to list the images of the character", async ({ world }, name: ActorName) => {
  const actor = await world.actor(name);
  world.response = await actor.send(`${CHARACTERS}/ListImages`, { id: world.characterId });
});

When("the {word} tries to list the shared tokens", async ({ world }, name: ActorName) => {
  const actor = await world.actor(name);
  world.response = await actor.send("tokens.v1.TokenService/List");
});
