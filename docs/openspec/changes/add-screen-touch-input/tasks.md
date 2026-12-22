# Tasks

## 1. Touch

- [x] 1.1 Add the `touch` device setting and validate touch messages server-side; verify with tests
- [x] 1.2 Handle pan, pinch zoom and token drag per touch mode in the client; verify on a touch-emulated Playwright run
- [x] 1.3 Add the GM touch lock; verify with a test
- [x] 1.4 Run `just server lint` and `just server test` and fix every reported issue
- [x] 1.5 Run `just client lint` and `npm run check` in client/ and fix every reported issue
- [x] 1.6 Scroll a long handout on the info board on operable screens, each on its own; verify with a Playwright test
- [x] 1.7 Add ping (long press and tool) and a ruler tool with "show others", refused server-side with `none` and the lock; verify with tests and a touch-emulated run
- [x] 1.8 Add the campaign distance setting (diagonal rule, feet per square); verify with tests

- [x] 1.10 Keep a user's pan and zoom on their own device, with "Follow table" and a GM "Move the table" toggle; verify with tests and a browser run
- [ ] 1.9 Add Playwright tests under `tests/` for the touch modes, the lock, ping (long press and tool), private and shared ruler, cancelled touches, the own view and "Move the table", and handout scrolling on a paired touch screen (only the logged-in case is in `info-board.spec.ts`), with a room file and a scene; so far only checked by a one-off local script

## Workflow follow-up

- Archive the change and update its entry in the milestone list in docs/openspec/README.md.
