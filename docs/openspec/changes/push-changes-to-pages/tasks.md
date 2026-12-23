# Tasks

Start after task groups 1 to 3 of `untangle-server-flow`: a failed change must not be announced, and pages read the active scene more often.

## 1. The event

- [x] 1.1 Add `Scenes.AfterLiveChange`, raised in the shared code of `pending.go`; verify with a table of every method that changes the scene that each raises one event that tells whether only the battle map changed, also a hidden entity, switching to a campaign without a scene, and `CampaignDeleted`
- [x] 1.2 Verify that a refused or failed change, a ping, a ruler and a refresh without a difference raise none, and that the event doesn't wait for a slow device
- [x] 1.3 Add `Campaigns.AfterMembersChange` for adding and removing users; verify with specs
- [x] 1.4 Add `Journals.AfterNotesChange` for writing, changing and deleting notes, which raised nothing; verify with specs

## 2. The WebSocket of the pages

- [x] 2.1 Add `shared/proto/pages/v1` and run `just proto`
- [x] 2.2 Add `application/services/updates`: topics per subscriber, bundling, `BeforeShutdown`; verify that a slow subscriber holds nothing up, that a hundred quick changes give a few signals, and that the last change always gets one
- [x] 2.3 Add the handler of `/api/v1/pages/{connectionId}` with the checks per topic; verify with component tests for a GM, a member, an outsider and nobody, and that following other topics replaces the earlier ones
- [x] 2.4 Share the session check of the screen WebSocket, and check who follows a campaign's journal again when a member is removed or it is deleted; verify that it ends then, when the token expires, the session is revoked, and on shutdown
- [x] 2.5 Send the message that keeps the connection alive
- [x] 2.6 Wire the hooks and the route in `components`
- [x] 2.7 Accept a WebSocket from a page on another port of the same host, and refuse other sites; verify with component tests

## 3. The pages

- [x] 3.1 Add a client helper that follows while the tab is visible, reads on every (re)connect, and reads once and stops when it is refused; verify with unit tests or Playwright
- [x] 3.2 GM page: follow the scene; verify with a Playwright test that a variant and a hidden entity changed in one tab show in another, that a form being filled in keeps its input, and that a slow read doesn't undo the answer of an action
- [x] 3.3 Journal page: replace the polling, for the entries and the info board controls; verify with Playwright that a revealed entry shows, a hidden one goes away, and a removed member loses the page

## 4. Devices, after `move-screens-out-of-engine`

- [ ] 4.1 Raise an event on the event bus when a screen connected or disconnected, after the list of connections changed
- [ ] 4.2 Let `devices.Monitor` signal differences: on connections, on the outcome of an instruction, and every 10 seconds while somebody is subscribed; verify with specs, also that it doesn't check without subscribers
- [ ] 4.3 Signal the devices topic when a device is paired, bound, revoked, connected or disconnected
- [ ] 4.4 GM page: replace the polling of statuses; verify with Playwright that a closed screen shows without a reload
- [ ] 4.5 Devices page: replace the polling
- [ ] 4.6 Update the docs on this: scenes.md ("Device statuses are polled"), scene-service.md ("every 10 seconds") and the topics in communication/updates.md, and run the checks of 6.1 again

## 5. Observability and docs

- [x] 5.1 Logs, `pages.Follow` and `updates.Signal` spans and the metric from design.md; verify with a tracing spec, and list them in docs/configuration/opentelemetry.md
- [x] 5.2 Update docs/architecture/communication/ (a page for it), server.md, scene-service.md, client.md, and authentication.md on when connections end
- [x] 5.3 Update the description of `session-check-interval` and run `just server documentation`

## 6. Checks

- [x] 6.1 Run `just proto-lint`, `just server checks`, `just client lint`, `npm run check` in client/ and the browser tests, and fix every reported issue

## Workflow follow-up

- `tests/business-rules/features/live-updates.feature` names the delta spec of this change: point it to `docs/openspec/specs/live-updates/spec.md` when archiving.
- Record anything deferred in an open change, then archive this one and update the milestone list in docs/openspec/README.md.
