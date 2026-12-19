# Design

## Context

A battle map file places art per entity ID; the state only holds hidden, removed and position per entity. An entity the map doesn't place is drawn as a placeholder.

## Decisions

None yet; settle them with the user before building.

## Open Questions

- Which files can be picked: the scene's assets, shared assets, or both?
- Can the size on the grid change with the art (a bear is larger than a druid)?
- Should a scene file be able to prepare alternative looks per entity?
- Is changed art dropped on a variant switch, or kept like a position?
