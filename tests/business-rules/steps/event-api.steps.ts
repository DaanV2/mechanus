import { type ActorName, Then, When, Given, type World } from "./fixtures";
import { expect } from "@playwright/test";

const SERVICE = "events.v1.EventApiService";
const DAY_MS = 24 * 60 * 60 * 1000;

const inDays = (days: number) => new Date(Date.now() + days * DAY_MS).toISOString();
const request = (days: number) => ({ name: "rules", scopes: ["SCOPE_ALL_EVENTS"], expiresAt: inDays(days) });

async function createAs(world: World, name: ActorName, days: number): Promise<void> {
  const actor = await world.actor(name);
  world.response = await actor.send(`${SERVICE}/CreateToken`, request(days));
}

When("the {word} tries to create an API token", async ({ world }, name: ActorName) => {
  await createAs(world, name, 30);
});

When("the admin tries to create an API token that expires in the past", async ({ world }) => {
  await createAs(world, "admin", -1);
});

When("the admin tries to create an API token that expires after 3 years", async ({ world }) => {
  await createAs(world, "admin", 3 * 365);
});

Given("an API token of the admin", async ({ world }) => {
  const admin = await world.actor("admin");
  const { token, apiToken } = await admin.call<{ token: string; apiToken: { id: string } }>(
    `${SERVICE}/CreateToken`,
    request(30),
  );
  expect(token).toBeTruthy();
  world.apiToken = token;
  world.apiTokenId = apiToken.id;
});

When("the API token tries to list the API tokens", async ({ world, request: api }) => {
  world.response = await api.post(`/${SERVICE}/ListTokens`, {
    data: {},
    headers: { authorization: `Bearer ${world.apiToken}` },
  });
});

When("the {word} tries to revoke the API token", async ({ world }, name: ActorName) => {
  const actor = await world.actor(name);
  world.response = await actor.send(`${SERVICE}/RevokeToken`, { id: world.apiTokenId });
});

When("the {word} tries to read the messages", async ({ world }, name: ActorName) => {
  const actor = await world.actor(name);
  world.response = await actor.send(`${SERVICE}/ListMessages`);
});
