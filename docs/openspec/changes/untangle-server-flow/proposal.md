# Proposal

## Why

Parking lot (no milestone). A review of how a change flows through the server found that a scene change is made before the steps that can fail. When one of those fails, the GM gets an error for a change that did happen, or is left without an active scene while the screens still show the old one. Around it, the same outcome is reported in two ways, one answer is put together from several reads, and a token drag reads the room two or three times.

## What Changes

- A scene change first does everything that can fail (reading, validating, saving), then becomes active, then tells the devices. A change that fails leaves the scene as it was
- "The change happened, but a device could not be told" has one form, instead of a transition with an error next to `ErrDeviceUpdate`
- The active scene is returned from one snapshot, and reading map files for it doesn't hold up play
- A play action of a user reads the room once. For a touch device, that comes with `move-screens-out-of-engine`
- Leftovers of the new package layout: duplicate metrics and tracing code, services in two places, `DeviceService` doing three jobs
- Which campaign is being played moves out of `SceneService` to a `SessionHandler` it uses, and what services tell each other about goes over one event bus
- Who may see and change what is decided in the services, the handlers only check the role and translate the answer
- CLAUDE.md gets the rules this follows from, and the linter checks the layer boundaries

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `scene-control`: a scene change that fails leaves the active scene as it was

## Impact

- server/application/services/scenes, server/application, server/components
- server/infrastructure/transport/grpc (scene handlers), server/infrastructure/outputs/screen
- server/.golangci.yml, CLAUDE.md, docs/architecture
- Do task groups 1 and 2 before `save-state-during-play`, which changes the same code and needs to know whether something changed, and groups 1 to 3 before `push-changes-to-pages`, which announces changes and reads the active scene more often. The path of play actions from the screens is part of `move-screens-out-of-engine`, the other rules that were in handlers were moved by `move-rules-out-of-handlers`, which is done; tasks 4.8 and 4.9 are about who may see and change what
