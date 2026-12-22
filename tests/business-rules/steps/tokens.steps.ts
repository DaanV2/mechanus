import { callRPC, sendRPC } from "../../lib/api/client";
import { Given, When, type ActorName } from "./fixtures";

const CHARACTERS = "campaigns.v1.CharacterService";

Given("the member has a character", async ({ request, world }) => {
  const { token } = await world.actor("member");
  const body = { campaignId: world.campaignId, name: "Aragorn" };
  const { character } = await callRPC<{ character: { id: string } }>(request, `${CHARACTERS}/Create`, body, token);
  world.characterId = character.id;
});

When("the {word} tries to change the token of the character", async ({ request, world }, name: ActorName) => {
  const { token } = await world.actor(name);
  // Without looks, so it takes no image
  const body = { id: world.characterId, looks: [] };
  world.response = await sendRPC(request, `${CHARACTERS}/SetToken`, body, token);
});

When("the {word} tries to list the images of the character", async ({ request, world }, name: ActorName) => {
  const { token } = await world.actor(name);
  world.response = await sendRPC(request, `${CHARACTERS}/ListImages`, { id: world.characterId }, token);
});

When("the {word} tries to list the shared tokens", async ({ request, world }, name: ActorName) => {
  const { token } = await world.actor(name);
  world.response = await sendRPC(request, "tokens.v1.TokenService/List", {}, token);
});
