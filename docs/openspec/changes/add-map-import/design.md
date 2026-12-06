# Design

## Context

The Universal VTT import is built: `mechanus maps import` writes a battle map and its image into a scene's folder (see docs/configuration/battle-maps.md, "Importing maps"). Dungeondraft conversion is not: its files are recognised and refused.

## Decisions

- Importers convert into the battle map format; what it can't hold is left out and listed. Keeping walls and lights is the `add-map-walls-and-lights` change
- Dungeondraft maps are converted from Dungeondraft's own format (`.dungeondraft_map`), which can probably be used better than the open format. Until that format is specified, the reader is a stub that says so and points to Universal VTT
- A file is read as Universal VTT whatever its extension, except `.dungeondraft_map`. Files are size limited
- The scene doesn't have to be configured yet, so a map can be imported before its scene is written
- A file name that isn't a valid scene ID is turned into one (`The Cave` becomes `The-Cave`) and the command says so. A scene ID given with `--scene` is checked as it is
- An import fails when a file it would write is there already. `--force` overwrites those files. `--clean-all` empties the scene's folder first, and needs no `--force`; the scene file is outside that folder and stays
- Nothing is removed or replaced until the new map has been read and checked
- The command only handles flags and output. The import is a use case in `application`, `infrastructure` reads and writes the files, `components` wires them

## Risks / Trade-offs

- `--clean-all` deletes every asset of the scene, also with a mistyped `--scene` → the command lists what it removed, and refuses when the imported file is in that folder
- Exported images can be large (the sample map is 4800 × 3300), which may exceed the maximum texture size of weaker TV or tablet GPUs → task 1.5
- Only one real export (format 0.3, PNG) has been tried; an image written as a `data:` URI is rejected

## Open Questions

- The specification of the Dungeondraft format (task 1.2): what a `.dungeondraft_map` holds, and where the map image comes from. It is believed to refer to separate asset packs. The fixture `tests/test-data/maps/tavern.dungeondraft_map` supports this: it holds no image, has `"uses_default_assets": true` and refers to Dungeondraft's built-in textures by `res://textures/...` paths (108 of them). Still open: whether those textures can be read outside Dungeondraft, and how custom asset packs are referenced (the tavern uses none, its `asset_manifest` is empty)
