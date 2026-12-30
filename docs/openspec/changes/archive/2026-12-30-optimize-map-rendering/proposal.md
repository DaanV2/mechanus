# Proposal

## Why

No milestone yet (parking lot). An imported Dungeondraft map is hundreds to thousands of placements of a few dozen textures, and it is drawn on whatever the table has: a TV or tablet GPU. Fewer draw calls helps every device, so this change doesn't wait for measurements.

Instancing is already used where it was easiest: props of one texture in one layer are an instance group, and the client draws each group as a single Pixi `ParticleContainer`. What is still drawn one at a time:

- **Doors and windows**: the converter makes one layer for each wall (`door-<wall id>`) and one for each Dungeondraft layer, so the same door texture on 40 walls is 40 groups of one or two instances, each its own `ParticleContainer` and draw call.
- **Walls**: a path layer is one `TilingSprite` for each segment, all sharing the wall texture, each its own draw.
- **Particles are one texture each**: a run of props over several textures is one draw call for each texture, where plain sprites batch across textures.

## What Changes

- The converter merges the door and prop groups of neighbouring layers that share a texture, and draws the doors and windows of all walls as one layer above the walls
- The client draws props as sprites in one container, so Pixi batches them across textures, instead of one `ParticleContainer` for each group
- Walls of one texture are drawn as one mesh instead of one `TilingSprite` for each segment

The map still looks the same, apart from a door now also covering a wall that crosses it: no change to what a map file can say.

Polygon batching is left for later and recorded in `add-terrain-blending`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None: nothing observable changes, so no requirement does.

## Impact

- `server/infrastructure/vttrpg/dungeondraft` conversion (`props`, `wall`)
- `client/src/lib/2d/layers/` (`entity-layer.ts`, `shape-layer.ts`)
