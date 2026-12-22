# Proposal

## Why

Milestone M3 (Live play on the battle map). Table screens are often touch screens; players should be able to interact with them within limits the GM controls.

## What Changes

- Per-device `touch` room setting: `none`, `view` (pan, zoom, ping, measure; default) or `control` (move tokens as a configured role or user)
- GM can lock touch input live
- `control` acts as `touch_user` (an account) or `touch_role: gm`
- Ping (long press or tool) and ruler (tool) for paired touch screens and for logged-in users on their own devices; a ruler is private unless shared
- Campaign setting for how rulers count diagonals and the size of a square
- Open: handout scrolling and the other questions in design.md
- Decide whether touch screens scroll a long handout on the info board, which cuts it off (found while building the info board)

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `battle-maps`: adds touch input modes on screens, pings and rulers
- `campaigns`: adds the distance setting
- `screen-connection`: `Ping` is a map ping instead of an echo to one screen

## Impact

- room config, campaign storage, screen WebSocket validation, client input handling
