import { When, type ActorName } from "./fixtures";

const SERVICE = "scenes.v1.AuthoringService";

// The server checks the role before it looks at the request, so the refused requests can be empty
const ACTIONS = {
  "read the room": "GetRoomConfig",
  "read a scene": "GetSceneConfig",
  "save the room": "SaveRoomConfig",
  "save a scene": "SaveSceneConfig",
  "preview a scene": "PreviewScene",
};

for (const [action, method] of Object.entries(ACTIONS)) {
  When(`the {word} tries to ${action}`, async ({ world }, name: ActorName) => {
    const actor = await world.actor(name);
    world.response = await actor.send(`${SERVICE}/${method}`);
  });
}
