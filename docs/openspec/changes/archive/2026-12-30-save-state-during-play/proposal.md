# Proposal

## Why

Milestone M5 (Sessions & campaigns). Scene state is saved when a scene is loaded and when it is exited, including on a graceful shutdown. A crash, power cut or killed container loses everything played since the scene was loaded: token moves, fog, spawned entities.

## What Changes

- Scene state is also saved while a scene is played, shortly after it changes

## Capabilities

### Modified Capabilities

- `scene-control`: the state of the active scene survives an unclean stop

## Impact

- `SceneService`: saving after changes, without slowing down token drags
- Listens to `Scenes.AfterLiveChange` of the event bus, from `push-changes-to-pages` (its task group 1), so no change can be forgotten. That group can be built before the rest of that change, after task groups 1 and 2 of `untangle-server-flow`
