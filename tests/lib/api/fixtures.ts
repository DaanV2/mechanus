import type { Fixtures, PlaywrightTestArgs } from "@playwright/test";
import { Actor } from "./actor";

export interface ApiFixtures {
  /** The admin, logged in to the API */
  admin: Actor;
  /** Signs up a new user, logged in to the API, see {@link Actor.register} */
  newActor: (options?: { roles?: string[] }) => Promise<Actor>;
}

/** Only need `request`, so they work without a browser. In `beforeAll`, use `Actor.admin(request)` */
export const apiFixtures: Fixtures<ApiFixtures, object, PlaywrightTestArgs> = {
  admin: async ({ request }, use) => {
    await use(await Actor.admin(request));
  },
  newActor: async ({ request }, use) => {
    await use((options) => Actor.register(request, options));
  },
};
