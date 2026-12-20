# Tasks

## 1. Server

- [ ] 1.1 Add fog to scene state and rooms to the battle map format; verify with tests
- [ ] 1.2 Send screens fog per connection, filtering fogged tokens and rooms for non-GMs; verify with tests
- [ ] 1.3 Add the GM fog actions to the screen protocol; verify with tests
- [ ] 1.4 Run `just server lint` and `just server test` and fix every reported issue
- [ ] 1.5 Run `just proto-lint` after proto changes and fix every reported issue

## 2. Client

- [ ] 2.1 Render the fog layer and GM fog tools; verify with a Playwright test
- [ ] 2.2 Run `just client lint` and `npm run check` in client/ and fix every reported issue

## 3. Docs

- [ ] 3.1 Document rooms, the fog actions and fog in the scene model

## Workflow follow-up

- Archive the change and update its entry in the milestone list in docs/openspec/README.md.
