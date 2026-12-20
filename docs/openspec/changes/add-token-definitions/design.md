# Design

## Context

There is no token definition yet. `MapEntity` in a battle map file places an entity with an asset and a size, and an entity the map doesn't place is drawn as a placeholder. `models.Character` only has a name, campaign and owner.

## Decisions

- A token has one or more looks, each with art and a size in grid units. Alternative looks belong to the token, not to the scene's entity
- Tokens are shared, on a character, or in a scene. An entity can refer to any of the three
- A character's token is stored in the database with the character: players edit it while the server runs, and authored files are read-only at runtime
- The owner of a character and GMs may edit its token, the same people who may rename the character

## Open Questions

- Where are shared tokens stored: a config file, or the database? And where does a GM edit them?
- Do `asset` and `size` of a battle map's entity stay as an override of the token, or does the map only keep the position?
- Does linking an entity to a character always switch it to the character's token, or only when the entity has none of its own?
- Where do a player's uploads go (a folder per character?), and what limits apply to them?
