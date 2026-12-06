# Proposal

## Why

No milestone yet (parking lot). `add-map-import` converts the floors, walls, objects, paths, roofs, terrain and cave of a Dungeondraft map. Parts of the drawing are left out of that change, so an imported map looks plainer than it does in Dungeondraft.

## What Changes

- Draw water, including its border
- Draw map texts
- Draw wall, object and building shadows, and building wear
- Port the textures of Dungeondraft asset packs, if that is decided (see the open question in `add-map-import`)

Lights are kept by `add-map-walls-and-lights`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. The behaviour is listed with the layers of `add-map-import`; this change adds to them without changing a requirement, or adds its own once the layers are decided.

## Impact

- `server/infrastructure/vttrpg/dungeondraft` conversion
- battle map layers and the client renderer, as far as the above needs new ones
