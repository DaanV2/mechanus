# Tasks

## 1. Composer and refresh

- [ ] 1.1 Bring back the 20 specs on device status and timeouts, instruction metrics and tracing that were deleted when the packages moved: `device_monitor_test.go`, `metrics_test.go` and `tracing_test.go` in `git show 4d99ce9^:server/application/`, next to the code they test, and keep `recordingDriver` only where it is used; verify they pass on the current code and lint is clean
- [ ] 1.2 Add tests for what must not change: a token move, camera move and fog change followed by another change don't send the battle map again; verify they pass on the current code
- [ ] 1.3 Add `Composer` with the journal, ruler and character readers, used by `SceneService` and `Preview`; verify with unit tests for each reader failing, missing and not being read when no screen needs it, and for a cancelled request
- [ ] 1.4 Compare changes with `sent` instead of recomputing the previous instructions, copy live fields into it, and remove `board`, `ruler` and `looks`; verify with the tests of 1.2
- [ ] 1.5 Replace `JournalChanged` and `CampaignUpdated` with `Refresh`, and use it in `CharacterTokenChanged`; verify the info board, ruler and token component tests pass
- [ ] 1.6 Let `CampaignDeleted` empty the info boards itself and remove `OnJournalGone`; verify the component test for deleting the campaign being played
- [ ] 1.7 Logs and traces: `scenes.Compose` and `scenes.Refresh` spans, unreadable sources logged once as `Error`; verify with tests and update docs/configuration/opentelemetry.md
- [ ] 1.8 Update docs/architecture/scenes.md and docs/architecture/scene-service.md; verify no text names the removed methods

## 2. Dispatcher

- [ ] 2.1 Move the drivers, battle map drivers, room lookups and sending into `Dispatcher`, still called under the lock; verify the existing driver and scene tests pass
- [ ] 2.2 Pass the composer and dispatcher to `NewSceneService`, remove `SetJournal`, `SetRuler`, `SetCharacters` and `AddBattleMapDriver`, and update `components` and the tests; verify the server builds and starts
- [ ] 2.3 Replace `SceneListener` with the `OnSceneChange` hook and register the MQTT driver on it; verify the MQTT driver tests
- [ ] 2.4 Logs and traces: `scenes.Dispatch`, `devices.Update` and the instruction metrics are the same as before; verify with the tracing and metrics tests of 1.1
- [ ] 2.5 Update docs/architecture/scene-service.md (ports, adding a driver, reacting to scene changes); verify no text names the removed methods

## 3. Sending outside the lock

- [ ] 3.1 Add a queue per device to the dispatcher and wait for the devices after releasing the lock; verify with tests for order, a blocked device not holding up others, errors reaching the caller, and a cancelled request
- [ ] 3.2 Call the scene change hooks in the order of the transitions; verify with a test where the first transition has the slowest device
- [ ] 3.3 Wait for the queues in `BeforeShutdown`; verify with tests for a queue that empties and one that doesn't in time
- [ ] 3.4 Add component tests for the scenarios in specs/device-drivers/spec.md; verify they fail on the code before 3.1
- [ ] 3.5 Logs and traces: `scenes.Dispatch` includes the wait for the queue, and giving up at shutdown is logged as `Warn`; verify with tests and update docs/configuration/opentelemetry.md
- [ ] 3.6 Update the locking and sending part of docs/architecture/scene-service.md; verify it describes the queues

## 4. Checks

- [ ] 4.1 Remove the temporary notes about `SceneService` from CLAUDE.md ("Between services") and docs/architecture/server.md ("How services work together"), and update the hooks and calls listed there; verify nothing names this change or a removed hook
- [ ] 4.2 Run `just server lint`, `vet`, `test`, `vulncheck` and `documentation-check`, and the scene tests with `-race` in a Linux Go container (it needs cgo, which a Windows machine may lack); verify all pass

## Workflow follow-up

- Record anything deferred in an open change (CLAUDE.md, Deferred work).
- Archive the change and update its entry in the milestone list in docs/openspec/README.md.
