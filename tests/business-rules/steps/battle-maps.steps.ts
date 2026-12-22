import { sendRPC } from "../../lib/api/client";
import { When, type ActorName } from "./fixtures";

When("the {word} tries to lock the touch screens", async ({ request, world }, name: ActorName) => {
  const { token } = await world.actor(name);
  world.response = await sendRPC(request, "scenes.v1.SceneService/SetTouchLock", { locked: true }, token);
});
