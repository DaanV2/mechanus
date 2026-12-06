# Tasks

## 1. Rendering

- [ ] 1.1 Decide per item how a battle map holds it (layer kind, or part of an existing one) and update the specs
- [ ] 1.2 Work out the layout of the cave bitmap (`cave.bitmap`: 1484 values for the 35 × 20 tavern, 394 for the 16 × 11 test map) and of the tiles (`tiles.cells`, `lookup`), then convert them; verify with fixtures that have them
- [ ] 1.3 Convert paths; needs a fixture that has them
- [ ] 1.4 Draw roofs, with a way to hide them
- [ ] 1.5 Blend the edges between terrain textures in the client
- [ ] 1.6 Draw water, texts, shadows and building wear from a Dungeondraft map; verify with `tests/test-data/maps/tavern.dungeondraft_map`
- [ ] 1.7 Convert the rotation and outline of floors, and import levels beyond the ground level
- [ ] 1.8 Decide whether asset pack textures are ported, and implement it if so
- [ ] 1.9 Run `just server lint` and `just server test` and fix every reported issue

## Workflow follow-up

- Archive the change and update its entry in the milestone list in docs/openspec/README.md.
