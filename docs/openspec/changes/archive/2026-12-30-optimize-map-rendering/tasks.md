# Tasks

## 1. Converter

- [x] 1.1 Merge instance groups of one texture in neighbouring layers (props across layers), and draw the doors and windows of all walls as one layer; verify with a converter test on the tavern
- [x] 1.2 Check the tavern's picture before and after, doors especially; they looked wrong below the walls, so they are above

## 2. Client

- [x] 2.1 Draw instance groups as sprites in one container instead of one `ParticleContainer` for each group; verify against the tavern
- [x] 2.2 Draw a path layer as one mesh instead of one `TilingSprite` for each segment, and walls of one texture next to each other as one mesh; verify against the tavern

## 3. Verify

- [x] 3.1 Run `just server lint`, `just server test`, `just server vet`, `just server vulncheck`, `just client lint` and `npm run check` and fix every reported issue
- [x] 3.2 Update `docs/configuration/battle-maps.md` and the `map-import` spec if they describe the layer a door is in or the order doors are drawn in
- [x] 3.3 Run `just spec validate`; archive the change and remove it from the Parking lot in `docs/openspec/README.md`
