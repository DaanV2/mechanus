# Tasks

## 1. Import

- [x] 1.1 Implement `.dd2vtt` conversion; verify with a fixture-based test
- [x] 1.2 Specify the Dungeondraft format and the converted layers (replaces the stub): see 2 to 5
- [x] 1.3 Wire both into `mechanus maps import` and document it; verify the documented command runs
  - Run against the real tavern fixture with textures ported from a real Dungeondraft installation.
- [x] 1.4 Run `just server lint`, `just server test`, `just server vet`, `just server vulncheck`, `just client lint` and `npm run check` and fix every reported issue
- [ ] 1.5 Verify that an imported large map draws on a TV or tablet screen
  - The tavern (35 × 20 cells at 256 pixels, 8960 × 5120) draws in a desktop browser. Still to check: a weak TV or tablet GPU, and a 4800 × 3300 Universal VTT image.
- [x] 1.6 Make a scene ID from the file name, add `--force` and `--clean-all`, and move the import out of the command; verify with tests

## 2. Battle map format

- [x] 2.1 Add `polygon` and `path` layers and instance scale, mirroring and tint to the battle map model, with validation; verify with tests
- [x] 2.2 Document them in `docs/configuration/battle-maps.md` and in the `battle-maps` spec
- [x] 2.3 Send them to screens unchanged by the screen driver; verify with a driver test
- [x] 2.4 Draw polygon layers (tiled texture or colour, tint, opacity) in the client
- [x] 2.5 Draw path layers (textured strip along points) in the client
- [x] 2.6 Draw instance scale, mirroring and tint in the client

## 3. Texture port

- [x] 3.1 Read a Godot 3 PCK and decode its `.stex` textures to PNG; verify against a synthetic PCK in testdata, not the real assets
- [x] 3.2 Add the `mechanus maps import-assets [dir]` use case and command writing to `shared/dungeondraft/`; default install folders per OS, spans and an Info log; verify with unit tests of the use case, the package reader and the shared folder writer, and run it against a real install
- [x] 3.3 Document the command, including that the textures are not to be shared

## 4. Dungeondraft reader

- [x] 4.1 Parse `.dungeondraft_map` (`world.format` 3): header, patterns, walls, portals, objects and terrain; verify with `tests/test-data/maps/tavern.dungeondraft_map`
- [x] 4.2 Convert to battle map layers, with the texture of each reference taken from `shared:/dungeondraft/...`; compare the grid and size with `tavern.dd2vtt`
- [x] 4.3 Report textures that aren't ported: flat colour fallback, a list of the missing ones, and a non-zero exit saying to run `mechanus maps import-assets` and import again with `--force`; verify with tests
- [x] 4.4 List what isn't converted in the import report
- [x] 4.5 Draw roofs in a layer group that starts hidden, and let the GM show or hide a layer group (map file fields `group` and `hidden`, scene state, `SetLayerGroupVisible`, GM view); verify with tests

## 5. Deferred work

- [x] 5.1 Record everything the Dungeondraft import leaves out in the open change `improve-dungeondraft-render` (cave, tiles, paths, water, texts, shadows, building wear, floor rotation, levels, asset packs), and the blended terrain edges in `add-terrain-blending`, and lights in `add-map-walls-and-lights`

## Workflow follow-up

- Archive the change and update its entry in the milestone list in docs/openspec/README.md, once 1.5 is done.
