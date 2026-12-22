# Design

## Context

There is no token definition yet. `MapEntity` in a battle map file places an entity with an asset and a size, and an entity the map doesn't place is drawn as a placeholder. `models.Character` only has a name, campaign and owner.

## Decisions

- A token has one or more looks, each with art and a size in grid units. Alternative looks belong to the token, not to the scene's entity
- Tokens are shared, on a character, or in a scene. An entity can refer to any of the three
- A character's token is stored in the database with the character: players edit it while the server runs, and authored files are read-only at runtime
- The owner of a character and GMs may edit its token, the same people who may rename the character
- Shared tokens are versioned config files (YAML or JSON) in a `tokens` folder, which can have nested folders. Content packs bring their own in `packs/<pack id>/tokens/`: their ID is `<pack id>:<token id>`, files of a pack name them without the pack ID, and packs can't refer to each other
- A battle map only says where an entity stands and its rotation. Its `asset` and `size` are removed: art and size always come from the token. No migration, as this is before 1.0
- Placing a character on the map is a new action, separate from linking. Linking an existing entity to a character only gives control and keeps the entity's looks
- A player's uploads go in a folder per character, below one per player (`<player>/<character>`), so characters with the same name don't collide. Its owner and GMs may add and remove images, with the file size limit of GM uploads

- An entity names a scene or shared token with `token` and a character's with `character_token`. With `token`, a token of the scene comes before a shared one with the same ID
- A character's token is named after the character, so only its looks are stored

## Open Questions

- Are the player and character folders named by ID or by name? A name can change, and a user's name may not be a valid folder name
- Is there an in-app editor for shared tokens in this change, or are they files only until `add-scene-editor`?
- Can two shared tokens in different nested folders have the same ID, or is the folder part of the ID? Interim, as built: the ID is the file name, and two files with the same name are reported and neither is used
- Can a character be placed on the map more than once?
