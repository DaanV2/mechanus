# Proposal

## Why

Milestone M3 (Live play on the battle map). During play a character's look on the map changes (a druid turns into a bear), and a spawned character is only a placeholder. Asked for while designing `add-live-scene-adjust`.

## What Changes

- The GM changes an entity's token art live, chosen from the uploaded assets
- The GM can give a spawned entity art
- The chosen art is scene state

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `scene-control`: adds changing an entity's token art

## Impact

- scene state, `scenes/v1`, battle map drawing in the screen driver, GM view
