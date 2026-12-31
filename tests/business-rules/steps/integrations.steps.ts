import { expect } from "@playwright/test";
import { Then, When, type ActorName } from "./fixtures";

const SERVICE = "integrations.v1.IntegrationService";
const PASSWORD = "business-rules-broker-password";

// The server checks the role before it looks at the request, so the refused requests can be empty
const ACTIONS = {
  "read the integrations": "List",
  "save the hue bridge": "SaveHue",
  "save the mqtt broker": "SaveMqtt",
  "remove an integration": "Remove",
  "search for hue bridges": "DiscoverHueBridges",
  "pair a hue bridge": "PairHue",
};

for (const [action, method] of Object.entries(ACTIONS)) {
  When(`the {word} tries to ${action}`, async ({ world }, name: ActorName) => {
    const actor = await world.actor(name);
    world.response = await actor.send(`${SERVICE}/${method}`);
  });
}

// MQTT, as the browser test of this page changes the Hue bridge of the same server
When("the admin saves a broker password", async ({ world }) => {
  const admin = await world.actor("admin");
  // Nothing listens there
  world.response = await admin.send(`${SERVICE}/SaveMqtt`, {
    broker: "tcp://127.0.0.1:1",
    username: "mechanus",
    password: PASSWORD,
  });
  expect(world.response.ok(), await world.response.text()).toBeTruthy();
});

Then("no answer about the integrations holds it", async ({ world }) => {
  const admin = await world.actor("admin");
  const list = await admin.send(`${SERVICE}/List`);
  expect(await world.response!.text()).not.toContain(PASSWORD);
  expect(await list.text()).not.toContain(PASSWORD);
  await admin.call(`${SERVICE}/Remove`, { id: "mqtt" });
});
