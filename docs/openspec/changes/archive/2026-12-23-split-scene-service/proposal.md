# Proposal

## Why

Parking lot (no milestone). `SceneService` does three jobs behind one lock: it keeps the scene being played, builds what devices show, and sends it to them. To build instructions it keeps copies of the journal, the distance settings and the character tokens, so the services owning that data have to tell it when a copy goes stale, and every way into a scene has to reload all of them. As devices are instructed while the lock is held, a slow light bridge also holds up token moves, journal edits and everything else the GM does.

## What Changes

- A composer builds the instructions of a scene from the journal, campaign and characters as they are at that moment, and keeps no copies
- A dispatcher owns the drivers and the room, and sends each device its instructions in order
- `SceneService` keeps the session: the campaign being played, the active scene and its state, and what the devices were last instructed with
- One refresh replaces the separate reactions to a changed journal, campaign and character token
- Devices are instructed outside the session's lock, so a slow device only holds up changes that need that device
- What a service needs is passed to its constructor; `SetJournal`, `SetRuler`, `SetCharacters` and `AddBattleMapDriver` go away
- `SceneListener` / `AddListener` become an event hook, and the campaign service no longer needs a separate hook for a journal that is gone

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `device-drivers`: a slow device no longer holds up later changes to other devices, and each device gets its instructions in the order of the changes

## Impact

- `server/application/services/scenes`, `server/application/services/campaigns`, `server/components`
- `server/infrastructure/outputs/mqtt` (scene events) and the tests that build a `SceneService`
- docs/architecture/scenes.md, docs/architecture/scene-service.md, docs/configuration/opentelemetry.md
- Simplifies `handle-released-targets` and `save-state-during-play`, which touch the same code
