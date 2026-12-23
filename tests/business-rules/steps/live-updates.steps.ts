import { expect } from "@playwright/test";
import { envelope } from "../../lib/api/updates";
import { Then, When, type ActorName } from "./fixtures";

When("the {word} tries to follow the {word}", async ({ request, world }, name: ActorName, topic: string) => {
  const { token } = await world.actor(name);
  const topics = [topic === "scene" ? { scene: {} } : { journal: { campaignId: world.campaignId } }];
  // An accepted stream stays open, which fails the step on its timeout
  world.response = await request.post("/updates.v1.UpdateService/Subscribe", {
    headers: { "Content-Type": "application/connect+json", Authorization: `Bearer ${token}` },
    data: envelope({ topics }),
    timeout: 5000,
  });
});

/** The refusal of a stream is in its last message, of which the answer to a refused one has no other */
Then("the updates are refused with {word}", async ({ world }, code: string) => {
  const body = await world.response!.body();
  const last = JSON.parse(body.subarray(5).toString()) as { error?: { code: string } };

  expect(last.error?.code).toBe(code);
});
