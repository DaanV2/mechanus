# Proposal

## Why

Milestone M3 (Live play on the battle map). Running combat needs hit points and conditions on screen. Turn order is `add-initiative-tracker`. Mechanus has no rules engine and no dice, so it offers generic primitives instead.

## What Changes

- Campaign-defined resource bars (current / max) with visibility everyone / owner / GM
- Campaign-defined condition tags with built-in icons and an optional round counter, and a GM "next round" action that lowers the counters
- Overlays: portraits in the `entities` overlay, and the `entities` overlay on views other than the battle map

## Capabilities

### New Capabilities

- `game-primitives`: resource bars, conditions on entities

### Modified Capabilities

- `screen-views`: adds entity portraits, and the entities overlay on all views

## Impact

- scene state, characters, campaign settings, `scenes/v1`, overlays in the client renderer, GM view
