# Proposal

## Why

No milestone yet (parking lot). The Dungeondraft import draws each terrain area with hard edges, as every splat pixel takes its strongest texture. Dungeondraft blends neighbouring terrain textures, so an imported map looks harsher than the original.

## What Changes

- Keep the blend weights of the terrain when importing, and draw the blend between terrain textures in the client

The requirements are written when this change is planned in detail; how the weights are stored in the battle map (a mask per texture, or a layer kind of its own) is still open.

## Capabilities

### New Capabilities

None yet.

### Modified Capabilities

None yet.

## Impact

- `server/infrastructure/vttrpg/dungeondraft` terrain conversion
- battle map model and the client renderer
