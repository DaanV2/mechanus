# Tasks

## 1. Released targets

- [x] 1.1 Decide the default per device kind and whether a device can override it (design.md) and update the spec
- [ ] 1.2 Settle what `reset` and `stop` do for lights and custom devices (design.md) and update the spec
- [ ] 1.3 Add the setting to the devices of the room file; verify with tests
- [ ] 1.4 Pass released targets to drivers and implement the behaviour; verify with tests
- [ ] 1.5 Release every target when a campaign switch (or deleting the current campaign) leaves no active scene; verify with tests
- [ ] 1.6 Update docs/architecture/scenes.md and the room file documentation
- [ ] 1.7 If [`split-scene-service`](../split-scene-service/) is done: stop emptying the info boards separately when the campaign being played is deleted, as releasing them blanks the screens; verify with the existing test
- [ ] 1.8 Run `just server lint` and `just server test` and fix every reported issue

## Workflow follow-up

- Archive the change and update its entry in the milestone list in docs/openspec/README.md.
