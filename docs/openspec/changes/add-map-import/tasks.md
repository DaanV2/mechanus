# Tasks

## 1. Import

- [x] 1.1 Implement `.dd2vtt` conversion; verify with a fixture-based test
- [ ] 1.2 Implement Dungeondraft conversion; verify with a fixture-based test
- [ ] 1.3 Wire both into `mechanus maps import` and document it; verify the documented command runs
  - Done for `.dd2vtt`. Remaining: wire in and document the Dungeondraft conversion of 1.2.
- [ ] 1.4 Run `just server lint` and `just server test` and fix every reported issue
  - Clean for the `.dd2vtt` import. Run again with 1.2 and the rest of 1.3.
- [ ] 1.5 Verify that an imported large map (4800 × 3300) draws on a TV or tablet screen

## Workflow follow-up

- Archive the change and update its entry in the milestone list in docs/openspec/README.md.
