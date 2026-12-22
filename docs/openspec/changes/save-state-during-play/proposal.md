# Proposal

## Why

Milestone M5 (Sessions & campaigns). Scene state is saved when a scene is loaded and when it is exited, including on a graceful shutdown. A crash, power cut or killed container loses everything played since the scene was loaded: token moves, fog, spawned entities.

## What Changes

- Scene state is also saved while a scene is played, shortly after it changes

## Capabilities

### Modified Capabilities

- `scene-control`: the state of the active scene survives an unclean stop

## Impact

- `application.SceneService`: saving after changes, without slowing down token drags
