# Tasks

## 1. Primitives

- [x] 1.1 Add bar definitions to campaign settings and bar values to scene state and characters; verify with tests
- [x] 1.2 Add condition tags with round counters and the "next round" action; verify counter expiry with tests
- [x] 1.3 Add the API for definitions and values, refusing players what they don't control or see; verify with business rules scenarios
- [x] 1.4 Run `just server lint` and `just server test` and fix every reported issue
- [x] 1.5 Run `just proto-lint` after proto changes and fix every reported issue

## 2. Overlays and views

- [x] 2.1 Add portraits and the `entities` overlay on all views, with bars and conditions; verify visually and with a Playwright test
- [x] 2.2 Add GM controls for definitions, bars, conditions and "next round"; verify with a Playwright test
- [x] 2.3 Add the player panel on the screen view; verify with a Playwright test
- [x] 2.4 Run `just client lint` and `npm run check` in client/ and fix every reported issue

## Workflow follow-up

- Archive the change and update its entry in the milestone list in docs/openspec/README.md.
