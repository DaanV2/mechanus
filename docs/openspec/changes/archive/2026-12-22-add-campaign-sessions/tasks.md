# Tasks

## 1. State keying

- [x] 1.1 Key scene state by campaign + scene; verify with tests (no migration of existing state before 1.0, see design.md)
- [x] 1.2 Run `just server lint` and `just server test` and fix every reported issue

## 2. Sessions

- [x] 2.1 Add the session object and campaign switching; verify with tests
- [x] 2.2 Persist and restore the active scene on restart; verify with an integration test (`server/tests/integration`)
- [x] 2.3 Add a campaign switcher to the GM view; verify with a Playwright test
- [x] 2.4 Make the info board show the journal of the campaign being played; verify with tests
- [x] 2.5 Run `just client lint` and `npm run check` in client/ and fix every reported issue

## Workflow follow-up

- Archive the change and update its entry in the milestone list in docs/openspec/README.md.
