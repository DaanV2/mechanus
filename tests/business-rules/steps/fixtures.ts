import type { APIRequestContext, APIResponse } from "@playwright/test";
import { createBdd, test as base } from "playwright-bdd";
import { callRPC, createUserAndLogin, login } from "../../lib/api/client";
import { User } from "../../lib/users/create";

export type ActorName = "owner" | "member" | "outsider" | "gm" | "admin";

export interface Actor {
  user: User;
  token: string;
}

/** What one scenario knows: who takes part, and what happened so far */
export interface World {
  actor(name: ActorName): Promise<Actor>;
  campaignId: string;
  characterId: string;
  /** The answer to the last `When` step */
  response?: APIResponse;
  /** What a page was told that tried to follow something */
  answer?: string;
}

/** Makes the account of an actor, with the roles the name asks for */
async function createActor(request: APIRequestContext, name: ActorName): Promise<Actor> {
  if (name === "admin") {
    const user = User.createAdmin();

    return { user, token: await login(request, user) };
  }

  const user = User.createRandom();
  let token = await createUserAndLogin(request, user);
  if (name !== "gm") return { user, token };

  const admin = await login(request, User.createAdmin());
  const { users } = await callRPC<{ users: { id: string; name: string }[] }>(
    request,
    "users.v1.UserService/List",
    {},
    admin,
  );
  const id = users.find((found) => found.name === user.name)?.id;
  await callRPC(request, "users.v1.UserService/SetRoles", { id, roles: ["gm"] }, admin);
  // The roles are part of the token, so the GM needs a new one
  token = await login(request, user);

  return { user, token };
}

// Not the `test` of lib/fixtures: that one watches the browser for errors, and these scenarios have no browser
export const test = base.extend<{ world: World }>({
  world: async ({ request }, use) => {
    const actors = new Map<ActorName, Actor>();

    await use({
      campaignId: "",
      characterId: "",
      async actor(name) {
        const actor = actors.get(name) ?? (await createActor(request, name));
        actors.set(name, actor);

        return actor;
      },
    });
  },
});

export const { Given, When, Then } = createBdd(test);
