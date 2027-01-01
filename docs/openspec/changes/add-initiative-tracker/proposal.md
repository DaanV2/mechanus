# Proposal

## Why

Milestone M3 (Live play on the battle map). Running combat needs turn order on screen. Split from `add-game-primitives`.

## What Changes

- Initiative order with hand-entered values, turn and round tracking
- The `initiative` overlay
- The initiative order on the info board view

## Capabilities

### New Capabilities

- `initiative`: turn order and rounds

### Modified Capabilities

- `screen-views`: adds the initiative overlay and initiative on the info board

## Impact

- scene state, `scenes/v1`, overlays in the client renderer, info board, GM view
- Builds on `add-game-primitives`
