import { expect, type APIRequestContext } from "@playwright/test";
import { Campaign } from "../../lib/api/campaigns";
import { callRPC, sendRPC } from "../../lib/api/client";
import { Given, Then, When, type ActorName, type World } from "./fixtures";

const SERVICE = "campaigns.v1.CampaignService";

/** Whether the campaign is in the overview of the actor */
async function sees(request: APIRequestContext, world: World, name: ActorName): Promise<boolean> {
  const { token } = await world.actor(name);
  const { campaigns = [] } = await callRPC<{ campaigns?: Campaign[] }>(request, `${SERVICE}/List`, {}, token);

  return campaigns.some((campaign) => campaign.id === world.campaignId);
}

async function userId(request: APIRequestContext, world: World, name: ActorName): Promise<string> {
  const { user } = await world.actor(name);
  const { token } = await world.actor("admin");
  const { users } = await callRPC<{ users: { id: string; name: string }[] }>(
    request,
    "users.v1.UserService/List",
    {},
    token,
  );

  return users.find((found) => found.name === user.name)!.id;
}

async function removePlayer(
  request: APIRequestContext,
  world: World,
  by: ActorName,
  player: ActorName,
): Promise<void> {
  const body = { campaignId: world.campaignId, userId: await userId(request, world, player) };
  world.response = await sendRPC(request, `${SERVICE}/RemovePlayer`, body, (await world.actor(by)).token);
}

Given("a campaign owned by the owner", async ({ request, world }) => {
  const { token } = await world.actor("owner");
  world.campaignId = (await Campaign.create(request, token)).id;
});

Given("the member plays in the campaign", async ({ request, world }) => {
  const { token } = await world.actor("owner");
  const { user } = await world.actor("member");
  await Campaign.addPlayer(request, token, world.campaignId, user.name);
});

When("the {word} tries to edit the campaign", async ({ request, world }, name: ActorName) => {
  const { token } = await world.actor(name);
  const body = { id: world.campaignId, name: Campaign.randomName() };
  world.response = await sendRPC(request, `${SERVICE}/Update`, body, token);
});

When("the {word} tries to change the distance setting of the campaign", async ({ request, world }, name: ActorName) => {
  const { token } = await world.actor(name);
  const body = { id: world.campaignId, name: Campaign.randomName(), feetPerSquare: 10 };
  world.response = await sendRPC(request, `${SERVICE}/Update`, body, token);
});

When("the {word} tries to add a player to the campaign", async ({ request, world }, name: ActorName) => {
  const { token } = await world.actor(name);
  // Someone who isn't in the campaign yet
  const { user } = await world.actor("outsider");
  // The outsider adding themselves is the same request
  const body = { campaignId: world.campaignId, username: user.name };
  world.response = await sendRPC(request, `${SERVICE}/AddPlayer`, body, token);
});

When("the {word} tries to delete the campaign", async ({ request, world }, name: ActorName) => {
  const { token } = await world.actor(name);
  world.response = await sendRPC(request, `${SERVICE}/Delete`, { id: world.campaignId }, token);
});

When("the member leaves the campaign", async ({ request, world }) => {
  await removePlayer(request, world, "member", "member");
});

When("the admin removes the owner from the campaign", async ({ request, world }) => {
  await removePlayer(request, world, "admin", "owner");
});

/** `allowed`, or the Connect error code the server refused with */
Then("the request is {word}", async ({ world }, outcome: string) => {
  const response = world.response!;
  const actual = response.ok() ? "allowed" : ((await response.json()) as { code: string }).code;

  expect(actual).toBe(outcome);
});

Then("the {word} no longer sees the campaign", async ({ request, world }, name: ActorName) => {
  expect(await sees(request, world, name)).toBe(false);
});

Then("the {word} still sees the campaign", async ({ request, world }, name: ActorName) => {
  expect(await sees(request, world, name)).toBe(true);
});
