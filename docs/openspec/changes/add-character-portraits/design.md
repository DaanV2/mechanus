# Design

## Context

`add-game-primitives` adds portraits to the `entities` overlay, which shows all visible entities of the scene. Entities have no art of their own yet: battle map files place art per entity ID.

## Decisions

None yet; settle them with the user before building.

## Open Questions

- Where does an entity's art come from: a field on the scene's entity, the battle map's token, or the linked character? Probably the entity's token, now that `add-token-definitions` gives tokens looks, but not settled
- Does the choice replace the `entities` overlay's "all visible entities", or is it a separate overlay?
- May a hidden entity be shown as a portrait?
- Are portraits dropped on a variant switch, like live adjustments?
