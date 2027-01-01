import { When, type ActorName } from "./fixtures";

const SERVICE = "scenes.v1.PrimitiveService";

When("the {word} tries to define the bars of the campaign", async ({ world }, name: ActorName) => {
  const actor = await world.actor(name);
  const definitions = { bars: [{ name: "HP", visibility: "BAR_VISIBILITY_OWNER" }] };
  world.response = await actor.send(`${SERVICE}/SetDefinitions`, { campaignId: world.campaignId, definitions });
});

When("the {word} tries to start the next round", async ({ world }, name: ActorName) => {
  const actor = await world.actor(name);
  world.response = await actor.send(`${SERVICE}/NextRound`);
});
