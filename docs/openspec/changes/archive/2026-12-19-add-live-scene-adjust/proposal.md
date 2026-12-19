# Proposal

## Why

Milestone M4 (The room comes alive). The GM needs to tweak lights, volume and custom devices mid-scene without editing the scene.

## What Changes

- `SceneService.Adjust` to change a light or music target live, sending only the changed fields
- Named presets for custom targets in scene files, activated through the same call
- `SceneService.ClearAdjustment` to drop one target's adjustment
- GM view controls for lights, music and presets
- Adjustments stored as scene state overrides
- Choosing the already active variant no longer drops adjustments

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `scene-control`: adds live adjustments
- `scene-config-files`: adds custom presets to scene files

## Impact

- `scenes/v1`, scene config and state, GM view
- Character portraits (`add-character-portraits`) and token art (`add-token-art`) are separate changes
