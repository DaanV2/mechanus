# Design

## Context

The failures in this table, and the number of room reads below, were seen by running throwaway specs. The rest comes from reading the code.

| Failure | What happens now |
| --- | --- |
| The room can't be read in `Activate` | No scene is active, the saved session already names the new scene, the screens show the old one |
| The session can't be saved in `Activate` | No scene is active, the screens show the old one |
| The room can't be read in `SetVariant` | An error, but the variant did change. Trying again instructs the devices, and never calls the `OnSceneChange` hooks: the variant is no longer different |

- `Activate` calls `exit`, which clears the active scene, before it saves the new scene and the session. `change` mutates before `transition` reads the room. `Reset` saves the fresh state before the room is read.
- `keepLive` updates `sent` before `updateBattleMaps` reads the room. When that fails, `sent` says the devices know of a move or fog change they never got.
- The room is read from the database, for the paired devices, so these failures are as likely as any database error (see `SQLITE_BUSY` in `fix-known-small-issues`).
- A GM moving a token reads the room 2 times, a touch device 3 times, a ping 2 or 3. Each lists the rooms folder, stats the file and queries the paired devices.
- `SceneServiceHandler.active` takes the lock of `SceneService` 7 times for one answer, so it can mix two scenes. `ActiveLayerGroups` reads and parses the map file while holding it, after every change.

## Goals / Non-Goals

**Goals:**

- An error means nothing changed
- The order of a change is the same in every method

**Non-Goals:**

- Changing the composer, the dispatcher's queues, or composing under the lock: the order of changes depends on it
- A cache of the room in `SceneService`: it is owned by the config store and `DeviceService`

## Decisions

### The order of a change

1. Load and validate, compose the next scene, and read the room
2. Save. For `Activate` the session is last: until it is saved, the old scene is still the one that is resumed
3. Swap: the active scene, `sent`, the campaign. In memory, so it can't fail
4. Queue the work for the devices, release the lock, wait for them

`change` mutates the state in place, so it reads the room first. What is left after the mutation is composing, which only fails for a variant that isn't configured, and `SetVariant` refuses those. The room isn't read when it is known beforehand that no device has to be told; every other change within the scene reads it, also when it turns out that nothing differs. A room that can't be read must not block deleting the campaign being played, switching to a campaign without a scene, resetting a scene that isn't active, or moving a hidden entity.

Alternative: mutate a copy of the state. That copies all entities and fog for every drag, for a failure that can't happen.

A touch lock that was lifted is put back on every failure, not only when saving the old scene fails.

### One form for device failures

Methods return a result with the transition and the errors per device. `error` only means that nothing changed. The result also says whether the scene changed when no device had to be told, which a nil `pending` now hides (moving a hidden entity, switching to a campaign without a scene): `push-changes-to-pages` announces changes from it. `ErrDeviceUpdate`, `splitDeviceErrors` and the `tell` / `tellLive` pair go away, and the scene handlers can share what they now each repeat: log, map the error, add the active scene.

### One snapshot

`SceneService` returns one value with everything `ActiveScene` needs, taken in one lock. It names the map file; its layer groups are read after the lock is released, through a port for reading maps instead of the output driver.

### The room is read once per action

`showOnMap`, `SetCamera` and moving an entity pass the room they read on to `updateBattleMaps`. The check that a screen shows a battle map becomes part of the move and fog change, under the same lock, instead of a call before it.

The touch settings of a paired device are checked before that, in the screen controller, with a read of their own: a touch device reads the room 2 times instead of 3. `move-screens-out-of-engine` moved the check into the use case, so it now reads the room once.

### A package per service

Every service gets its own package in `application/services/`. Pairing, the paired devices and the monitor share `devices`: they are about the same thing, and the split of the device service stays inside it. Creating the admin account on the first start is no service and stays in `application`. What services share for traces and metrics is in `application/observability`, which knows no service.

### The session handler and the event bus

`SessionHandler` keeps the campaign being played and owns the `SessionStore`. `SceneService` gets it in its constructor, and the handler knows nothing of scenes being played. `SwitchCampaign` and `CampaignDeleted` stay on `SceneService`: the campaign has to change together with the active scene and `sent`, or a failed switch leaves half a change. So the methods that change the handler are unexported, and called under the lock of `SceneService`. Its own lock only makes reading the campaign safe.

The `EventBus` in `application/events` holds every event of the services, also those of campaigns, journals, characters and scenes, which had hooks of their own. It groups `events.Hooks` by subject: no queue, nothing kept for later. A service gets the group it raises in its constructor, and `components.ConnectEvents` is the one place that says who listens. It isn't in `engine`, which can't import `infrastructure`.

- `Sessions.AfterSwitch` is raised after the lock is released and before waiting for the devices, like `Scenes.AfterLiveChange`. Nobody listens yet: a switch raises `AfterLiveChange` too, which the pages follow
- A deleted campaign is one event, `Campaigns.AfterDelete`, not a second one of the session
- The pages WebSocket hears of events through `updates.Service`, which knows who follows what and bundles quick changes. The screen WebSocket stays with the dispatcher: a screen needs its instructions in order, and its errors go back to the GM

Alternative: let `SceneService` react to `AfterSwitch`. A hook returns nothing, so a switch could no longer be refused, nor return the devices that failed.

### Layer rules in the linter

`depguard` already runs. Written rules alone didn't hold: `engine/screens` imported `infrastructure`, and `ScreenManager.SetController` was a setter, until `move-screens-out-of-engine`. Known violations are listed as exceptions with the change that removes them.

`infrastructure` may not import `application` at all, without exceptions: the imports it still has fail the linter until task 5.3 removes them.

### Wording of the rules

For "Key conventions" in CLAUDE.md:

- **Order of a change**: do everything that can fail (read, validate, save) first, then change what is in memory, then tell others (devices, hooks). An error means nothing changed.
- **Partly failed**: when the change happened but a device could not be told, return that in the result, not as an `error`. There is one result type for it.
- **A handler checks, decodes, calls one use case and encodes the answer.** It doesn't use another handler, a store or a driver. The same action through gRPC and the WebSocket calls the same use case.
- **In or out**: a package either receives requests (`transport`) or drives something (`outputs`), not both.
- **One snapshot**: an answer about live state comes from one call that takes the lock once, not from several getters.
- **Interfaces belong to whoever uses them**, next to the code that calls them. A new service gets its own package in `application/services/<name>`.

### Observability

No new spans. Failing before the swap fails the span of the method, as now. Device failures stay a `Warn` with the device, and don't fail the span of the change. Nothing new at `Info`, and no secrets are involved.

## Risks / Trade-offs

- [A scene whose state was saved but that never became active] → harmless: it is the fresh or resumed state, which the next activation loads. When a variant was asked for, the saved state is already on it, without the live adjustments of the variant before
- [A switch that fails after the scene being left was saved] → its saved state has the touch lock lifted, the one being played keeps it. Only shows when the server then stops without shutting down
- [The snapshot reads layer groups of a scene that was just left] → they belong to the map in the same snapshot, so the answer still fits together

## Open Questions

- Where the ports and the code that calls services go, now that `infrastructure` may not import `application`. The drivers in `outputs` and `scenestore` need the interfaces and types of the ports: move those to `engine`, or to a package of their own. The handlers in `transport` call services: move them out of `infrastructure` to a layer of their own, or let them define interfaces for what they call
