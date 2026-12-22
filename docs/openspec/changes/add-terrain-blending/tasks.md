# Tasks

## 1. Blending

- [ ] 1.1 Resolve the open questions in design.md, and write the requirements as a delta spec
- [ ] 1.2 Keep the splat weights in the Dungeondraft import; verify with `tests/test-data/maps/tavern.dungeondraft_map`
- [ ] 1.3 Draw the blend in the client
- [ ] 1.4 Check whether polygons of one texture (terrain, floors, roofs) batch in Pixi or cost a draw call each; if they do, draw them from one geometry. Left out of `optimize-map-rendering`
- [ ] 1.5 Run `just server lint` and `just server test` and fix every reported issue

## Workflow follow-up

- Archive the change and update its entry in the milestone list in docs/openspec/README.md.
