# Proposal

## Why

Milestone M3 (Live play on the battle map). During play the GM wants to put the art of chosen characters on a screen, on top of whatever it shows: the NPC the party is talking to over the scenery, for example. Asked for while designing `add-live-scene-adjust`.

## What Changes

- The GM picks, per screen target, which characters are shown as portraits, live
- Art per entity, chosen from the uploaded assets
- The choice is scene state

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `screen-views`: adds GM-chosen character portraits on any view

## Impact

- scene state, scene config (entity art), `scenes/v1`, client renderer, GM view
- Builds on `add-game-primitives`, which draws the `entities` overlay with portraits on every view. This change adds choosing who is shown, live.
