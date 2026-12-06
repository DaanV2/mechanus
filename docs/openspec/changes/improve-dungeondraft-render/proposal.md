# Proposal

## Why

No milestone yet (parking lot). `add-map-import` converts the terrain, floors, walls, doors and props of a Dungeondraft map. Other parts of the drawing are left out of that change, so an imported map looks plainer than it does in Dungeondraft.

## What Changes

- Convert the cave bitmap and tiles (their layout in the file has to be worked out first), and paths (no fixture has any yet)
- Draw roofs, which need a way to show and hide them, as they cover the map
- Blend the edges between terrain textures, which the import draws hard-edged
- Draw water, including its border, map texts, shadows of walls and objects, and building wear
- Convert the rotation and outline of floors, and import levels other than the ground level
- Port the textures of Dungeondraft asset packs, if that is decided

Lights are kept by `add-map-walls-and-lights`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `map-import`: converts more of a Dungeondraft map

## Impact

- `server/infrastructure/vttrpg/dungeondraft` conversion
- battle map layers and the client renderer, as far as the above needs new ones
