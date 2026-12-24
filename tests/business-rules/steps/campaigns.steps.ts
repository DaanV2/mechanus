import { expect } from "@playwright/test";
import { Campaign } from "../../lib/api/campaigns";
import { Given, Then, When, type ActorName, type World } from "./fixtures";

const SERVICE = "campaigns.v1.CampaignService";

/** Whether the campaign is in the overview of the actor */
async function sees(world: World, name: ActorName): Promise<boolean> {
  const actor = await world.actor(name);
  const { campaigns = [] } = await actor.call<{ campaigns?: Campaign[] }>(`${SERVICE}/List`);

  return campaigns.some((campaign) => campaign.id === world.campaignId);
}

async function removePlayer(world: World, by: ActorName, player: ActorName): Promise<void> {
  const admin = await world.actor("admin");
  const userId = await admin.userId((await world.actor(player)).name);
  const actor = await world.actor(by);
  world.response = await actor.send(`${SERVICE}/RemovePlayer`, { campaignId: world.campaignId, userId });
}

Given("a campaign owned by the owner", async ({ world }) => {
  world.campaignId = (await Campaign.create(await world.actor("owner"))).id;
});

Given("the member plays in the campaign", async ({ world }) => {
  const member = await world.actor("member");
  await Campaign.addPlayer(await world.actor("owner"), world.campaignId, member.name);
});

When("the {word} tries to edit the campaign", async ({ world }, name: ActorName) => {
  const actor = await world.actor(name);
  const body = { id: world.campaignId, name: Campaign.randomName() };
  world.response = await actor.send(`${SERVICE}/Update`, body);
});

When("the {word} tries to change the distance setting of the campaign", async ({ world }, name: ActorName) => {
  const actor = await world.actor(name);
  const body = { id: world.campaignId, name: Campaign.randomName(), feetPerSquare: 10 };
  world.response = await actor.send(`${SERVICE}/Update`, body);
});

When("the {word} tries to add a player to the campaign", async ({ world }, name: ActorName) => {
  const actor = await world.actor(name);
  // Someone who isn't in the campaign yet. The outsider adding themselves is the same request
  const outsider = await world.actor("outsider");
  const body = { campaignId: world.campaignId, username: outsider.name };
  world.response = await actor.send(`${SERVICE}/AddPlayer`, body);
});

When("the {word} tries to delete the campaign", async ({ world }, name: ActorName) => {
  const actor = await world.actor(name);
  world.response = await actor.send(`${SERVICE}/Delete`, { id: world.campaignId });
});

When("the member leaves the campaign", async ({ world }) => {
  await removePlayer(world, "member", "member");
});

When("the admin removes the owner from the campaign", async ({ world }) => {
  await removePlayer(world, "admin", "owner");
});

/** `allowed`, or the Connect error code the server refused with */
Then("the request is {word}", async ({ world }, outcome: string) => {
  const response = world.response!;
  const actual = response.ok() ? "allowed" : ((await response.json()) as { code: string }).code;

  expect(actual).toBe(outcome);
});

Then("the {word} no longer sees the campaign", async ({ world }, name: ActorName) => {
  expect(await sees(world, name)).toBe(false);
});

Then("the {word} still sees the campaign", async ({ world }, name: ActorName) => {
  expect(await sees(world, name)).toBe(true);
});
