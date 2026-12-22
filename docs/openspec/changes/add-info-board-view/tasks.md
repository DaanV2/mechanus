# Tasks

`add-campaign-journal` is done first.

## 1. Info board server

- [ ] 1.1 Add the handout to the screen instruction, scene state and `screens/v1` screen state, filled from the journal without hidden entries; verify with tests
- [ ] 1.2 Re-instruct info boards when the journal changes, and add the GM's show / clear handout call to `scenes/v1`; verify with component tests
- [ ] 1.3 Add the re-instruct span, log handout picks at Info and missing entries at Warn (design.md, Observability)
- [ ] 1.4 Run `just server lint`, `just server test`, `just server vet`, `just server vulncheck` and `just proto-lint` and fix every reported issue

## 2. Info board client

- [ ] 2.1 Draw the info board on screens; verify with a Playwright test
- [ ] 2.2 Add "show on info board" and clear to the journal page; verify with a Playwright test
- [ ] 2.3 Update docs/architecture/scenes.md and docs/configuration/scene-files.md
- [ ] 2.4 Run `just client lint` and `npm run check` in client/ and fix every reported issue

## Workflow follow-up

- Record anything deferred in an open change, then archive this one and update the milestone list in docs/openspec/README.md.
