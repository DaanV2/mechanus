# Design

## Context

What the client does today (`client/src/lib/2d/layers/`):

- `entity-layer.ts`: each instance group becomes one `ParticleContainer` with one `Particle` per instance. Position, rotation, vertex, uvs and colour are static and uploaded once. A group is one container, so one draw call, and groups never merge across layers.
- `shape-layer.ts`: a path layer is one `TilingSprite` for each segment (`createPathLayer`), a polygon layer one `Graphics` (`createPolygonLayer`). The texture comes from the shared `TextureCache`, so it is loaded and uploaded once, whatever the number of users.
- `textures.ts`: one texture for each asset URL.

What the converter emits (`server/infrastructure/vttrpg/dungeondraft/convert.go`): `props` groups props by texture, but only within the layer it is called with. `wall` calls it for each wall (`door-<node id>`), `objects` for each Dungeondraft layer, and `portals` once. The same door texture on many walls ends up as many groups.

## Goals / Non-Goals

**Goals**
- Fewer draw calls and less work to build a map with many placements of the same texture, on every device
- The same picture, apart from the door order below

**Non-Goals**
- Changing the battle map format or what the server sends
- Culling, level of detail, tiling the map into chunks, or caching a layer to one texture (a map like the tavern at 8960 × 5120 is larger than the maximum texture size of many weak GPUs)
- Polygons: recorded in `add-terrain-blending`
- Measuring: the change is an improvement on any device, so it isn't gated on numbers

## Decisions

- **Merge where the order allows.** Two groups of the same texture can be one when nothing drawn between them overlaps in a way that shows. The converter knows the layer order (`z`, then `rank`), so it is the place to merge: groups of the same texture in layers that are next to each other in that order become one group in one layer
- **Doors below walls.** All doors and windows of walls become one layer drawn below the walls, instead of one layer after each wall. Today a door is drawn right after its wall, so this changes the picture where a door and a wall overlap
- **Props as sprites.** Instances are `Sprite`s in one `Container`, so Pixi batches runs of them across textures, where a `ParticleContainer` is one texture and so one draw call for each group. Position, scale, rotation, mirroring and tint are set once, as the particles do now. Sprites are heavier than particles to build, so `cullable` and `isRenderGroup` are left to the implementation to try
- **Walls as one mesh.** Segments of one path layer share a texture and tile along their length. One mesh with a quad for each segment (UVs tiled with the texture set to repeat, as `repeating` already does) draws a wall in one call. Walls of the same texture next to each other in the layer order can share a mesh the same way
- **Keep the texture cache as the single owner of textures.** Nothing creates its own copy; merged groups use the same cached texture

## Risks / Trade-offs

- Doors below walls: a wall drawn over a door may hide part of it, depending on the wall's width and the door's size. The tavern is the check, and the client has no pixel test, so this is compared by eye. If it looks wrong, doors go back above the walls
- Sprites are heavier than particles when there are thousands of instances of one texture. The tavern has at most 16 of one texture. If a large map is slower, a long run of one texture can stay a `ParticleContainer`
- Many different textures stay many draw calls beyond Pixi's per-batch texture limit; reducing that needs an atlas, which this change doesn't do

## Open Questions

None.
