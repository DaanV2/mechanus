# Proposal

## Why

No milestone yet (parking lot). Universal VTT files describe walls, doors, windows, lights and ambient light, but the battle map format has no place for them, so `mechanus maps import` leaves them out. A GM who wants them later has to import the map again. Layer kinds are added with the feature that needs them, and no planned change needs these yet, so this change is built together with the first one that does.

## What Changes

- Battle map layers for walls (including doors and windows) and lights
- The Universal VTT import keeps that data instead of dropping it
- The Dungeondraft import keeps its lights (`lights` of a level) the same way; its walls and portals are drawn by `add-map-import`, but their line-of-sight use belongs here

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `battle-maps`: adds wall and light layers

## Impact

- battle map model and `docs/configuration/battle-maps.md`
- `server/infrastructure/vttrpg/uvtt` conversion
- screen driver and client renderer, depending on the feature that uses the layers
