# Tasks

## 1. Import

- [x] 1.1 Implement `.dd2vtt` conversion; verify with a fixture-based test
- [ ] 1.2 Specify the Dungeondraft format and the converted layers (replaces the stub): see 2 to 5
- [ ] 1.3 Wire both into `mechanus maps import` and document it; verify the documented command runs
  - Done for `.dd2vtt`. Remaining: the Dungeondraft conversion and the exit error for missing textures (4.3), and documentation of `import-assets`.
- [ ] 1.4 Run `just server lint` and `just server test` and fix every reported issue
  - Run again with the rest of the work below.
- [ ] 1.5 Verify that an imported large map (4800 × 3300, and the tavern at 256 pixels per cell) draws on a TV or tablet screen
- [x] 1.6 Make a scene ID from the file name, add `--force` and `--clean-all`, and move the import out of the command; verify with tests

## 2. Battle map format

- [ ] 2.1 Add `polygon` and `path` layers and instance scale, mirroring and tint to the battle map model, with validation; verify with tests
- [ ] 2.2 Document them in `docs/configuration/battle-maps.md` and in the `battle-maps` spec
- [ ] 2.3 Send them to screens unchanged by the screen driver; verify with a driver test
- [ ] 2.4 Draw polygon layers (tiled texture or colour, tint, opacity) in the client
- [ ] 2.5 Draw path layers (textured strip along points) in the client
- [ ] 2.6 Draw instance scale, mirroring and tint in the client
- [ ] 2.7 Draw blended terrain edges in the client (see Open Questions)

## 3. Texture port

- [ ] 3.1 Read a Godot 3 PCK and decode its `.stex` textures to PNG; verify against a synthetic PCK in testdata, not the real assets
- [ ] 3.2 Add the `mechanus maps import-assets [dir]` use case and command writing to `shared/dungeondraft/`; default install folders per OS, spans and an Info log; verify with component tests and run it against a real install
- [ ] 3.3 Document the command, including that the textures are not to be shared

## 4. Dungeondraft reader

- [ ] 4.1 Parse `.dungeondraft_map` (`world.format` 3): header, patterns, walls, portals, objects, paths, roofs, terrain and cave; verify with `tests/test-data/maps/tavern.dungeondraft_map`
  - Godot values like `Vector2( 1, 2 )`, `PoolVector2Array( ... )` and `PoolIntArray( ... )` are strings in the JSON and need their own parser.
- [ ] 4.2 Convert to battle map layers, with the texture of each reference taken from `shared:/dungeondraft/...`; compare the grid and size with `tavern.dd2vtt`
- [ ] 4.3 Report textures that aren't ported: flat colour fallback, a list of the missing ones, and a non-zero exit saying to run `mechanus maps import-assets` and import again with `--force`; verify with tests
- [ ] 4.4 List what isn't converted (lights, water, texts, shadows, building wear) in the import report

## 5. Deferred work

- [x] 5.1 Record water, texts, shadows and building wear in the open change `improve-dungeondraft-render`, and lights in `add-map-walls-and-lights`

## Workflow follow-up

- Archive the change and update its entry in the milestone list in docs/openspec/README.md.
