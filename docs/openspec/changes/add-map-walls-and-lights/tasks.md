# Tasks

## 1. Format and import

- [ ] 1.1 Resolve the open questions in design.md and update the specs
- [ ] 1.2 Add wall and light layers to the battle map model and document them; verify with tests
- [ ] 1.3 Keep walls, doors, windows and lights in the Universal VTT import; verify with a fixture-based test
  - Fixture: `tests/test-data/maps/tavern.dd2vtt` (6 KB, placeholder image) has `line_of_sight`, `objects_line_of_sight`, `portals`, `lights` and `environment`.
- [ ] 1.4 Keep the lights of a Dungeondraft map in its import (`server/infrastructure/vttrpg/dungeondraft`); verify with `tests/test-data/maps/tavern.dungeondraft_map`
- [ ] 1.5 Run `just server lint` and `just server test` and fix every reported issue

## Workflow follow-up

- Archive the change and update its entry in the milestone list in docs/openspec/README.md.
