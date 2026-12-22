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

The GM view reports token files that can't be loaded. Changes show the next time the scene is activated. Entities that refer to a token that isn't there are drawn as placeholders.

## Character tokens

The player of a character, and GMs, set its looks with `campaigns.v1.CharacterService/SetToken`; the images have to be existing shared images. There is no page for it yet, and players can't upload images yet. A change shows on the battle maps right away.

Linking an entity to a character during play only gives its player control, the entity keeps its own token.

## Content packs

A [content pack](./content-packs.md) brings shared tokens in `packs/<pack id>/tokens/`. Outside the pack their ID is `<pack id>:<token id>`, such as `goblin-caves:monsters/goblin`; in the pack's own files the ID without the pack means the pack's token, also when you have one with that ID. A pack can't refer to another pack.
