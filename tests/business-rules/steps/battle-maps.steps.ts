import { When, type ActorName } from "./fixtures";

When("the {word} tries to lock the touch screens", async ({ world }, name: ActorName) => {
  const actor = await world.actor(name);
  world.response = await actor.send("scenes.v1.SceneService/SetTouchLock", { locked: true });
});
