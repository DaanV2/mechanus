# Proposal

## Why

Milestone M3 (Live play on the battle map). Table screens are often touch screens; players should be able to interact with them within limits the GM controls.

## What Changes

- Per-device `touch` room setting: `none`, `view` (pan, zoom, ping, measure; default) or `control` (move tokens as a configured role or user)
- GM can lock touch input live
- `control` acts as `touch_user` (an account) or `touch_role: gm`
- Built: the setting, the lock and pan / pinch zoom / token drag. Open: ping and measure, and handout scrolling (see design.md)
- Decide whether touch screens scroll a long handout on the info board, which cuts it off (found while building the info board)

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `battle-maps`: adds touch input modes on screens

## Impact

- room config, screen WebSocket validation, client input handling
