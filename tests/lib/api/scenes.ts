import type { Actor } from "./actor";

const SERVICE = "scenes.v1.SceneService";

export interface ActiveScene {
  entities: { id: string; position?: { x?: number; y?: number } }[];
}

/** What a GM or admin does with the scene being played. There is one for the whole server, so tests share it */
export namespace Scene {
  export async function activate(actor: Actor, sceneId: string): Promise<void> {
    await actor.call(`${SERVICE}/Activate`, { sceneId });
  }

  /** Activates the scene and puts it back as configured */
  export async function restore(actor: Actor, sceneId: string): Promise<void> {
    await activate(actor, sceneId);
    await reset(actor, sceneId);
  }

  export async function reset(actor: Actor, sceneId: string): Promise<void> {
    await actor.call(`${SERVICE}/Reset`, { sceneId });
  }

  /** Switches the variant, or back to the base of the scene without one */
  export async function setVariant(actor: Actor, variantId?: string): Promise<void> {
    await actor.call(`${SERVICE}/SetVariant`, { variantId });
  }

  export async function active(actor: Actor): Promise<ActiveScene> {
    const { active } = await actor.call<{ active: ActiveScene }>(`${SERVICE}/GetActive`);

    return active;
  }

  /** Where the entity was moved to, `undefined` while it is where the scene puts it */
  export async function position(actor: Actor, entityId: string) {
    return (await active(actor)).entities.find((entity) => entity.id === entityId)?.position;
  }
}
