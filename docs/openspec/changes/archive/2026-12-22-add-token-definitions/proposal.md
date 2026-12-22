# Proposal

## Why

Milestone M3 (Live play on the battle map). A token's art and size are set per entity in each battle map file, so the same goblin or druid is set up again on every map, and a player's character has no look of its own. Came up while settling the open questions of `add-token-art`.

## What Changes

- A token definition: a name and one or more looks, each with art and a size on the grid
- Tokens are defined in three places: shared (usable in every scene), on a player's character (follows it into any scene), or in a scene
- A scene's entity refers to a token from any of the three
- Content packs bring shared tokens of their own
- The owner of a character and GMs edit the character's token and upload images for it
- The GM places a character on the map, once per scene, with its token and controlled by its player
- GMs edit shared tokens as files or in the app
- **Breaking**: battle map files no longer set an entity's art and size, its token does

## Capabilities

### New Capabilities

- `tokens`: token definitions with their looks, where they are defined and who may edit them

### Modified Capabilities

- `asset-management`: a player can upload and delete images for their own character
- `battle-maps`: an entity's art and size come from its token
- `scene-control`: adds placing a character on the map

## Impact

- scene config, battle map format, characters in the database, asset upload, `scenes/v1` and `campaigns/v1`, campaign and GM pages
- `add-token-art` builds on it to switch looks during play
- The scene editor (`scene-authoring` spec) lists entities, so it needs a way to pick their token, and `AuthoringService` must carry the new entity fields or saving drops them
