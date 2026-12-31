import type { APIResponse } from "@playwright/test";
import { createBdd, test as base } from "playwright-bdd";
import { Actor } from "../../lib/api/actor";
import { apiFixtures, type ApiFixtures } from "../../lib/api/fixtures";

export type ActorName = "owner" | "member" | "outsider" | "gm" | "admin";

/** What one scenario knows: who takes part, and what happened so far */
export interface World {
  actor(name: ActorName): Promise<Actor>;
  campaignId: string;
  characterId: string;
  /** The API token of the scenario */
  apiToken?: string;
  apiTokenId?: string;
  /** The answer to the last `When` step */
  response?: APIResponse;
  /** What a page was told that tried to follow something */
  answer?: string;
}

// Not the `test` of lib/fixtures: that one watches the browser for errors, and these scenarios have no browser
export const test = base.extend<ApiFixtures>(apiFixtures).extend<{ world: World }>({
  world: async ({ request, newActor }, use) => {
    const actors = new Map<ActorName, Actor>();

    /** The account of an actor, with the roles the name asks for */
    const create = async (name: ActorName): Promise<Actor> => {
      if (name === "admin") return Actor.admin(request);

      return newActor(name === "gm" ? { roles: ["gm"] } : {});
    };

    await use({
      campaignId: "",
      characterId: "",
      async actor(name) {
        const actor = actors.get(name) ?? (await create(name));
        actors.set(name, actor);

        return actor;
      },
    });
  },
});

export const { Given, When, Then } = createBdd(test);
