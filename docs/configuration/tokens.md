# Tokens

A token says how something looks on a battle map: a name and one or more **looks**, each with an image and a size on the grid. A battle map only says where an entity stands and how it is rotated ([battle-maps.md](./battle-maps.md)); its image and size come from its token. An entity without a token is a coloured disc of one cell with the name's initial.

The first look is the one that is drawn. Choosing another look during play is not built yet.

## Where tokens are defined

| Token     | Defined in                                   | Used by                | An entity refers to it with     |
| --------- | -------------------------------------------- | ---------------------- | ------------------------------- |
| Scene     | `tokens` in the [scene file](./scene-files.md) | That scene only        | `token: <token id>`             |
| Shared    | A file in the `tokens` folder                | Every scene            | `token: <folder>/<token id>`    |
| Character | The character, in the database               | Every scene            | `character_token: <character id>` |

An entity has either `token` or `character_token`, not both. With `token`, the scene's own token of that ID is used before a shared one.

```yaml
entities:
  - { id: innkeeper, kind: npc, name: Innkeeper, token: innkeeper }
  - { id: guard, kind: npc, name: Guard, token: goblin } # a shared token
tokens:
  - id: innkeeper
    name: Innkeeper
    looks:
      - { name: normal, asset: tokens/innkeeper.png } # in the scene's folder, or shared:/
```

## Shared tokens

One token per file, `.yaml`, `.yml` or `.json`, in `tokens/` next to your `scenes` folder. Folders can be nested as you like. The ID of a token is its path below `tokens/` without the extension, so `tokens/monsters/goblins/goblin.yaml` is `monsters/goblins/goblin`. Folder and file names may only hold letters, digits, `-` and `_`. Moving a file changes its ID.

```yaml
# tokens/monsters/goblins/goblin.yaml
version: 1
name: Goblin
looks:
  - { name: normal, asset: "shared:/tokens/goblin.png" }
  - { name: chief, asset: "shared:/tokens/goblin-chief.png", size: { x: 2, y: 2 } }
```

| Field   | Required | Description                                                     |
| ------- | -------- | --------------------------------------------------------------- |
| `name`  | yes      | Name of the token                                               |
| `looks` | yes      | At least one look, each with its own `name`                     |
| `asset` | yes      | Per look: the image. Shared tokens can only use `shared:/` ones |
| `size`  |          | Per look: grid units, at most 20. Default one cell              |

GMs can also create, change and delete their own shared tokens in the app: **Manage tokens** in the GM view. These are the same files; saving one there rewrites it, so comments in it are lost. Images are picked from the shared assets. The tokens of content packs are listed but can't be changed.

The GM view reports token files that can't be loaded. Changes show the next time the scene is activated. Entities that refer to a token that isn't there are drawn as placeholders.

## Character tokens

The player of a character, and GMs, edit its token on the character's page: open it under **Characters** (your own), or select the character's name on the campaign page. A change shows on the battle maps right away.

Images uploaded there are stored in `shared/characters/<user id>/<character id>/`, one folder per character, with the same file types and size limit as [other assets](../architecture/communication/assets.md). A player's looks can only use images from that folder; a GM's can use any shared image. Deleting a character leaves its images, the GM removes them in the asset browser.

To put a character on the map, a GM picks it under **Place character** in the GM view. It gets an entity with the character's token that its player can move, once per scene. Linking an existing entity to a character only gives its player control, the entity keeps its own token.

## Content packs

A [content pack](./content-packs.md) brings shared tokens in `packs/<pack id>/tokens/`. Outside the pack their ID is `<pack id>:<token id>`, such as `goblin-caves:monsters/goblin`; in the pack's own files the ID without the pack means the pack's token, also when you have one with that ID. A pack can't refer to another pack.
