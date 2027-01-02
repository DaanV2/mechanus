# Tasks

## 1. A failed change changes nothing

- [x] 1.1 Let `Activate`, `Reset`, `SwitchCampaign` and `change` follow the order in design.md; verify with specs that fail reading the room, saving either state and saving the session, and check the active scene, the session and the devices. With a room that can't be read, deleting the campaign being played, switching to a campaign without a scene and resetting an inactive scene still work
- [x] 1.2 Verify that a variant switch that failed calls the `OnSceneChange` hooks when tried again
- [x] 1.3 Update `sent` for live changes only once the room is read; verify with a move and a fog change that fail, followed by another change
- [x] 1.4 Put a lifted touch lock back on every failure; verify with a spec
- [x] 1.5 Logs and traces: a failure before the swap fails the span of the method; verify with the tracing specs
- [x] 1.6 Update "Order and waiting" in docs/architecture/scene-service.md

## 2. One result

- [x] 2.1 Return the transition and the device errors in one result, `error` only when nothing changed; remove `ErrDeviceUpdate`, `tellLive` and `splitDeviceErrors`. `outputs/screen/controller.go` checks `ErrDeviceUpdate` too
- [x] 2.2 Let the result say whether the scene changed, also when no device had to be told; verify with a hidden entity that is moved and a switch to a campaign without a scene
- [x] 2.3 Share the logging, error mapping and answer of the scene handlers; verify the handler specs and `failed_calls_test.go` still pass

## 3. One snapshot, one room read

- [x] 3.1 Return the active scene from one snapshot; verify with a spec that switches scenes while it is read
- [x] 3.2 Read layer groups outside the lock through a port of their own, and remove `LayerGrouper` from the battle map driver
- [x] 3.3 Check that a screen shows a battle map under the lock of the move or fog change itself, so a move, camera move, fog change, ping and ruler read the room once. Within `SceneService` they do, `ShowsBattleMap` is the second read; verify by counting the reads. The touch settings of a paired device are still read on their own, see `move-screens-out-of-engine`

## 4. Package leftovers

- [x] 4.1 One place for the span attributes and device metrics that `application` and `services/scenes` both define, and name the tracer after its package; update docs/configuration/opentelemetry.md
- [ ] 4.2 Split `devices.Service`: pairing sessions and codes, paired devices and their tokens, and the room with their bindings, which is created once
- [x] 4.3 Move the services in `application` to `application/services/`, see "A package per service" in design.md, with one import alias per package (`appscenes`, not `scenes0`)
- [ ] 4.4 Move `journals.Reader` to its consumer, next to `RulerReader`
- [ ] 4.5 Give `KeyManager` its rotation in the constructor, instead of `WithRotation` after the `JWTService` exists
- [x] 4.6 Move the campaign being played and the `SessionStore` out of `SceneService` to a `SessionHandler` it gets in its constructor, which tells the `SessionEvents` of an event bus, see "The session handler and the event bus" in design.md; verify with specs for a switch, a failed switch, the campaign already being played and a deleted campaign
- [x] 4.7 Move the hooks of the campaign, journal, character and scene services to the event bus, with who listens in `components.ConnectEvents`; verify with a spec that a change in the services reaches a page over its WebSocket
- [x] 4.8 Move who may see and change a campaign, character, journal entry or note from the gRPC handlers to `campaigns.Service`, `characters.Access` and `journals.Access`; verify the handler specs still pass
- [ ] 4.9 Do the same for what is left in the handlers: which own characters are listed and which images a look may use (`characters` gets a GM flag for both), whose invites someone may list and revoke (`visibleInvites`), and who sees all information and the roles of a user. The last two depend on the admin role, which `campaigns.Caller` doesn't know; verify the handler specs still pass

## 5. Rules

- [ ] 5.1 Add the rules in design.md, "Wording of the rules", to CLAUDE.md, "Key conventions"
- [x] 5.2 Add the layer boundaries of `pkg`, `engine` and `infrastructure` to `depguard`: `pkg` imports no other layer, `engine` no `infrastructure`, `application` or `proto`, `infrastructure` no `application`, and none of them `components` or `cmd`; verify that a forbidden import fails the linter
- [ ] 5.3 Resolve the open question in design.md, then remove the imports of `application` from `infrastructure`: 61 in `outputs`, `transport` and `persistence/stores/scenestore`, tests included; verify with `just server lint`, which fails until this is done
- [ ] 5.4 Add the remaining boundaries to `depguard`: `application` imports no `transport`, `outputs` or `assets`; `transport` no `scenestore`. List known violations with the change that removes them

## 6. Checks

- [ ] 6.1 Run `just server checks` and the browser tests, and fix every reported issue

## Workflow follow-up

- Record anything deferred in an open change, then archive this one and update the milestone list in docs/openspec/README.md.
