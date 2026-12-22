# Proposal

## Why

Milestone M3 (Live play on the battle map). A touch screen that moves tokens (`touch: control`) is set up with an account ID the app doesn't show, or with the GM's rights. A table all players share fits neither. Left open by `add-screen-touch-input`.

## What Changes

- `touch_user` names the account by username
- `touch_role: player` moves any token that some player controls
- The room editor gets controls for the touch settings. It keeps them when saving, but can only be set in the room file

Both are still to be decided, see design.md.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `battle-maps`: who a `control` screen acts as

## Impact

- room config, screen controller, docs/configuration/scene-files.md
