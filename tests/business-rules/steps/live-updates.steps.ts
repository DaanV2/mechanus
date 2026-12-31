import { expect } from "@playwright/test";
import { follow } from "../../lib/api/pages";
import { Then, When, type ActorName } from "./fixtures";

When("the {word} tries to follow the {word}", async ({ baseURL, world }, name: ActorName, topic: string) => {
  const { token } = await world.actor(name);
  world.answer = await follow(baseURL!, token, topic === "scene" || topic === "messages" ? topic : { journal: world.campaignId });
});

/** `following`, or why the server refused */
Then("the page is told {word}", async ({ world }, answer: string) => {
  expect(world.answer).toBe(answer);
});
