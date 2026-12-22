# Tasks

## 1. Journal server

- [ ] 1.1 Add the entry and note models, migration and repository; verify with integration tests
- [ ] 1.2 Add the journal service and `JournalService` in `campaigns/v1` with access checks in the handler; verify with component tests, hidden entries and private notes included
- [ ] 1.3 Log the entry and note changes at Info with user, campaign, entry and note IDs, never their text (design.md, Observability)
- [ ] 1.4 Run `just server lint`, `just server test`, `just server vet`, `just server vulncheck` and `just proto-lint` and fix every reported issue

## 2. Journal page

- [ ] 2.1 Add the journal page with entries and notes, linked from the campaign page; verify with a Playwright test
- [ ] 2.2 Add entry editing, hiding and the shared image picker for those managing the campaign; verify with a Playwright test
- [ ] 2.3 Document the journal in docs/
- [ ] 2.4 Run `just client lint` and `npm run check` in client/ and fix every reported issue

## Workflow follow-up

- Record anything deferred in an open change, then archive this one and update the milestone list in docs/openspec/README.md.
