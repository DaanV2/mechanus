# Tasks

## 1. Import

- [x] 1.1 Implement `.dd2vtt` conversion; verify with a fixture-based test
- [ ] 1.2 Specify the Dungeondraft format, then implement its conversion; verify with a fixture-based test
  - A stub recognises `.dungeondraft_map` files and says they aren't supported yet.
  - Fixture: `tests/test-data/maps/tavern.dungeondraft_map`. `tavern.dd2vtt` is the Universal VTT export of the same drawing, so both imports can be compared.
- [ ] 1.3 Wire both into `mechanus maps import` and document it; verify the documented command runs
  - Done for `.dd2vtt`. Remaining: wire in and document the Dungeondraft conversion of 1.2.
- [ ] 1.4 Run `just server lint` and `just server test` and fix every reported issue
  - Run again with 1.2 and the rest of 1.3.
- [ ] 1.5 Verify that an imported large map (4800 × 3300) draws on a TV or tablet screen
- [x] 1.6 Make a scene ID from the file name, add `--force` and `--clean-all`, and move the import out of the command; verify with tests

## Workflow follow-up

- Archive the change and update its entry in the milestone list in docs/openspec/README.md.
