# Proposal

## Why

Milestone M3 (Live play on the battle map). During play a character's look on the map changes (a druid turns into a bear), and a spawned character is only a placeholder. Asked for while designing `add-live-scene-adjust`.

## What Changes

- The GM switches an entity's token live to another of its looks, or to any image of the scene's or the shared assets with an optional size
- The GM can give a spawned entity art
- The chosen art and size are scene state, kept on a variant switch

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `scene-control`: adds changing an entity's token art

## Impact

- scene state, `scenes/v1`, battle map drawing in the screen driver, GM view
- Builds on `add-token-definitions`, which adds tokens with looks
