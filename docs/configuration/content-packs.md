# Content packs

A content pack is a folder with scenes and assets made by someone else, or that you want to keep together. Drop it in to add it, delete it to remove it. The server doesn't need a restart.

## Layout

```text
<app config dir>/
└── packs/
    └── goblin-caves/              The pack, its ID is the folder name
        ├── scenes/
        │   ├── lair.yaml          A scene file, see scene-files.md
        │   └── lair/              The scene's assets
        └── shared/                Assets shared between the pack's scenes
```

A pack's ID may only hold letters, digits, `-` and `_`. The GM view reports a folder with another name, and leaves its scenes out.

Scene and battle map files are the same as your own, see [scene-files.md](./scene-files.md) and [battle-maps.md](./battle-maps.md). The pack's scenes bind to the targets of your room file; a pack has no room file of its own.

## Names

A scene `lair` of the pack `goblin-caves` is known as `goblin-caves:lair`, so a pack never clashes with your own scenes or with another pack. Each keeps its own saved state. Renaming a pack's folder therefore makes its scenes start fresh.

Scenes of a pack don't belong to a campaign; a `campaign_id` in their file is ignored.

## Tokens

A pack can bring shared [tokens](./tokens.md) in `tokens/`, next to `scenes/` and `shared/`. Your own files use them as `goblin-caves:goblin-boss`; the pack's files use the plain ID.

## Referring to assets

In the files of a pack:

| Reference       | Means                                                                  |
| --------------- | ---------------------------------------------------------------------- |
| `maps/cave.png` | The file in the scene's own folder                                     |
| `shared:/x.png` | The pack's `shared/x.png`, or yours when the pack doesn't have the file |

A pack's files don't name the pack, so it works whatever its folder is called. A pack can't refer to another pack, or to files outside the folder a reference starts in.

In your own files, `goblin-caves:shared:/x.png` uses a file of the pack's shared folder.

## Editing

**Manage assets** lists the assets of the pack's scenes and of its shared folder, marked with the pack. You can upload, rename and delete them like your own. Replacing the pack with a newer version undoes those changes.

## Safety

Only use packs from people you trust: a pack's scenes can instruct the devices of your room. Links inside a pack are not followed.

## Example

[`docs/examples/battlemap/packs/goblin-caves`](../examples/battlemap/packs/goblin-caves) is a small pack with one scene.
