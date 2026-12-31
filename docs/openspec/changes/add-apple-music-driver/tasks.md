# Tasks

## 1. iTunes / Apple Music

- [ ] 1.1 Resolve the open question in design.md and record the decision
- [ ] 1.2 Implement the iTunes / Apple Music driver with its config set; verify with tests against a fake
- [ ] 1.3 Add the account linking flow; verify with a Playwright test where possible
- [ ] 1.4 Document setup in docs/configuration/integrations/apple-music.md
- [ ] 1.5 Run `just server lint` and `just server test` and fix every reported issue
- [ ] 1.6 Run `just client lint` and `npm run check` in client/ and fix every reported issue
- [ ] 1.7 A live volume or play / pause adjustment re-sends the whole instruction: don't restart the playlist when the source is unchanged; verify with a test

## Workflow follow-up

- Archive the change and update its entry in the milestone list in docs/openspec/README.md.
