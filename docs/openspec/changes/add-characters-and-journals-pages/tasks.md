# Tasks

## 1. Reading characters

- [ ] 1.1 Add `Get` to `CharacterService` and `own` to `ListCharactersRequest`, run `just proto` and `just proto-lint`
- [ ] 1.2 Implement both in the handler, service and repository; verify with component tests (member, outsider, GM, left campaign, deleted campaign, `list` without a campaign unchanged) and an integration test of the own characters query
- [ ] 1.3 Add business rules in `tests/business-rules` named after "Read a character" and "List own characters"
- [ ] 1.4 Logs and traces: no new spans or `Info` logs; check failures are logged once with the character or campaign id and go through `logging.From(ctx)`
- [ ] 1.5 Update the `CharacterService` row in `docs/architecture/communication/connectrpc.md` with `Get` and `own`

## 2. Characters pages

- [ ] 2.1 Build `/characters/` with the own characters and their campaign, and link it in the navigation bar
- [ ] 2.2 Build `/characters/edit/?id=` with rename, token and images, delete and the journal button
- [ ] 2.3 Replace the inline controls of the campaign page's character list with links to the edit page
- [ ] 2.4 In `tests/browser/general/campaigns/characters.spec.ts`, move the token, rename and delete steps to the edit page (adding a character stays on the campaign page), and cover the Characters page
- [ ] 2.5 Update "Character tokens" in `docs/configuration/tokens.md`: the token is edited on the character edit page, reached from the Characters page or the campaign page

## 3. Journals

- [ ] 3.1 Build `/characters/journal/?id=`, reusing the notes component, following the `journal` topic
- [ ] 3.2 Build `/journals/?campaign=`, linked in the navigation bar, following the `journal` topic
- [ ] 3.3 Cover both pages with Playwright: another member's view, adding a note, a note shared while the page is open
- [ ] 3.4 Describe the pages in `docs/journal.md`

## 4. Checks

- [ ] 4.1 Run `just server lint`, `just server test`, `just server vet`, `just server vulncheck` and `just server documentation-check`
- [ ] 4.2 Run `just client lint` and `npm run check` in client/

## Workflow follow-up

- [ ] Record anything deferred in an open change, then archive this change and update the milestone list in `docs/openspec/README.md`
