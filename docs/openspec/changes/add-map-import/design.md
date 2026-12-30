# Design

## Context

The Universal VTT import is built: `mechanus maps import` writes a battle map and its image into a scene's folder (see docs/configuration/battle-maps.md, "Importing maps"). Dungeondraft conversion is not: its files are recognised and refused.

A `.dungeondraft_map` is JSON (a Godot 3 dump) holding the drawing as vectors: floor patterns, walls, portals, objects, paths, roofs, lights, a terrain cell grid and a cave bitmap. It holds **no image**. Every texture is a `res://textures/...` reference into Dungeondraft's default assets (`uses_default_assets`), or into an asset pack listed in `asset_manifest`. Those default assets are in `Dungeondraft.pck` in the install folder: a Godot 3 PCK (format 1) whose textures are `.stex` files, each found through the `.import` file next to it (`path=` names the `.stex`, `source_file=` the original `res://textures/...png`).

## Decisions

- Importers convert into the battle map format; what it can't hold is left out and listed. Keeping walls and lights is the `add-map-walls-and-lights` change
- Dungeondraft maps are converted from Dungeondraft's own format, not from its Universal VTT export: the vectors keep floors, walls and objects separate, where the export is one flattened image
- **Texture port**: `mechanus maps import-assets [dir]` reads `Dungeondraft.pck` in `dir` and writes its textures as PNG to `shared/dungeondraft/<path under res://textures>` in the app config folder, so `res://textures/walls/wood.png` is `shared:/dungeondraft/walls/wood.png`. `dir` defaults to the usual install folder of the OS. The textures are copied from the user's own installation into their own config folder: they are never part of the repository or of a release, and tests use synthetic textures
- **Layers over shared textures**: the converted map isn't one composited image. It references the shared textures, so objects stay separate (fog and token features need that later) and the file stays small. The battle map format gains what an image layer can't do:
  - a `polygon` layer: a tiled texture (or flat colour) inside a polygon, with a tint and opacity, for floor patterns and terrain
  - a `path` layer: a texture stretched along a line of points, for walls
  - instances in an instance group that carry their own scale, mirroring and tint, next to the rotation they have
  - The client draws these with Pixi; the server validates them and sends them on
- **Terrain** is converted by the reader to those layers, so the format has no terrain concept: the splat map (4 texture weights per quarter cell) is cut into outlines, one polygon layer per area of each texture, holes included. Each pixel takes its strongest texture, so the edges between textures are hard
- **Missing textures**: a map is imported in full even when some of its textures aren't ported (the port was never run, or the map uses an asset pack). The map file only refers to textures that exist, as a screen can't be instructed with a reference to a missing asset. A missing floor, wall or terrain texture is drawn as a flat colour (its own `color` when it has one); a missing prop or door can't be sized without its texture and is left out. The command lists the missing textures and **exits with an error** saying what to run: `mechanus maps import-assets`, then the same import again with `--force`. The size of a wall (its texture's height) and of props is read from the ported files when the map is converted
- **Roofs** are drawn above everything, but in a **layer group** that starts hidden. Any battle map layer can have a `group` and say whether the group starts `hidden`; the GM shows or hides a group from the scene controls (`SetLayerGroupVisible`), the choice is kept in the scene state and the GM sees every group with whether it is drawn now. A roof is a rectangle along its ridge, as wide as the roof on both sides, from the points as they are (the roof's own `position` is ignored: the tavern's roofs line up with their floors that way)
- Out of scope, recorded in other changes: lights (`add-map-walls-and-lights`), blended terrain edges (`add-terrain-blending`), and cave drawings, tiles, paths, water, texts, shadows, building wear, floor rotation and further levels (`improve-dungeondraft-render`). The cave bitmap and tiles are not converted because their layout isn't understood yet; paths because no fixture has any
- A file is read as Universal VTT whatever its extension, except `.dungeondraft_map`. Files are size limited
- The scene doesn't have to be configured yet, so a map can be imported before its scene is written
- A file name that isn't a valid scene ID is turned into one (`The Cave` becomes `The-Cave`) and the command says so. A scene ID given with `--scene` is checked as it is
- An import fails when a file it would write is there already. `--force` overwrites those files. `--clean-all` empties the scene's folder first, and needs no `--force`; the scene file is outside that folder and stays
- Nothing is removed or replaced until the new map has been read and checked
- The command only handles flags and output. The import and the port are use cases in `application`, `infrastructure` reads and writes the files, `components` wires them

## Risks / Trade-offs

- `--clean-all` deletes every asset of the scene, also with a mistyped `--scene` → the command lists what it removed, and refuses when the imported file is in that folder
- Dungeondraft's textures are the vendor's: the EULA forbids redistributing, repackaging or bundling the software. The port only copies on the user's own machine and nothing ships them; documentation says not to share the `shared/dungeondraft` folder
- Exported images can be large (the sample map is 4800 × 3300), which may exceed the maximum texture size of weaker TV or tablet GPUs → task 1.5. Textures drawn tiled avoid one huge image, but a map of thousands of objects must still draw smoothly
- Only one real export (format 0.3, PNG) has been tried for Universal VTT; an image written as a `data:` URI is rejected
- Dungeondraft's file format isn't documented by its maker; it is specified here from the fixtures (`world.format` 3) and may change between Dungeondraft versions. The reader refuses other versions. Layers are drawn in Dungeondraft's layer order: terrain, then floors and props by layer (user layers 100 to 400), then walls, then the doors and windows of all walls as one layer, then the layers above walls. Rotations of props and doors are read as radians, that of floors (and their outlines) is not converted as nothing verifies it
- The tavern renders recognisably in the client from the ported textures (checked by running the server and a screen; the Universal VTT export of the same map is a placeholder image, so there is nothing to compare the picture with)

## Open Questions

- Whether textures of Dungeondraft asset packs (`.dungeondraft_pack`, listed in `asset_manifest`) are ported by the same command. The tavern uses none (its manifest is empty). A pack's license is its author's, so this waits for a decision (`improve-dungeondraft-render`)
- Whether a single 8960 × 5120 map built of tiled textures draws acceptably on a weak TV or tablet GPU (task 1.5). It draws on a desktop browser
