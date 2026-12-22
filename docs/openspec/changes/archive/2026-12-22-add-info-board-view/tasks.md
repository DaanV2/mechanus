# Tasks

## 1. Info board server

- [x] 1.1 Add the handout to the screen instruction, scene state and `screens/v1` screen state, filled from the journal without hidden entries; verify with tests
- [x] 1.2 Re-instruct info boards when the journal changes, and add the GM's show / clear handout call to `scenes/v1`; verify with component tests
- [x] 1.3 Add the re-instruct span, log handout picks at Info and missing entries at Warn (design.md, Observability)
- [x] 1.4 Run `just server lint`, `just server test`, `just server vet`, `just server vulncheck` and `just proto-lint` and fix every reported issue

## 2. Info board client

- [x] 2.1 Draw the info board on screens; verify with a Playwright test
  - Covered by a browser test with a mocked screen connection: a scene file can't name the campaign a test creates. The full chain was checked once by hand against a running server
- [x] 2.2 Add "show on info board", clear and each entry's ID to the journal page; verify with a Playwright test
  - Covered by a browser test with a mocked scene service; the calls are covered by server component tests
- [x] 2.3 Update docs/architecture/scenes.md and docs/configuration/scene-files.md
- [x] 2.4 Run `just client lint` and `npm run check` in client/ and fix every reported issue

## Workflow follow-up

- Record anything deferred in an open change, then archive this one and update the milestone list in docs/openspec/README.md.
