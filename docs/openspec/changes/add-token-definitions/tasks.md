# Tasks

## 1. Definitions

- [ ] 1.1 Settle the Open Questions in design.md and update the specs
- [ ] 1.2 Add tokens with looks to the domain, with shared tokens from (nested) config files and scene tokens; verify with tests (built with the interim ID rule in design.md, open until the nested-folder question is settled)
- [x] 1.3 Store a token on a character, editable by its owner and GMs; verify with tests, including a refused edit of another player's character
- [x] 1.4 Let entities refer to a token, draw its first look on battle maps and remove `asset` and `size` from the map's entities; verify with tests
- [ ] 1.5 Let the GM place a character on the map; verify with tests and a Playwright test
- [x] 1.6 Read the shared tokens of content packs (`packs/<pack id>/tokens/`), identified by `<pack id>:<token id>`; a plain ID in a pack's file means the pack's token, also when the GM has one with that ID; verify with tests

## 2. Editing

- [ ] 2.1 Let a player upload and delete images for their own character only, and limit the art of their looks to that folder (until then `SetToken` accepts any shared image); verify with tests
- [ ] 2.2 Add editing a character's token to the campaign page; verify with a Playwright test
- [ ] 2.3 Give GMs the way to edit shared tokens that 1.1 settled on; verify with tests
- [ ] 2.4 Update docs/architecture/scenes.md (tokens are described; placing, uploads and editing still to add)
- [ ] 2.5 Let the scene editor (`add-scene-editor`) pick the token of an entity; verify with a Playwright test
- [ ] 2.6 Run the server, client and proto lint and tests and fix every reported issue

## Workflow follow-up

- Archive the change and update its entry in the milestone list in docs/openspec/README.md.
