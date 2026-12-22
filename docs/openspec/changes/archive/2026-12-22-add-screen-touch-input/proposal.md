# Proposal

## Why

Milestone M3 (Live play on the battle map). Table screens are often touch screens; players should be able to interact with them within limits the GM controls.

## What Changes

- Per-device `touch` room setting: `none`, `view` (pan, zoom, ping, measure; default) or `control` (move tokens as a configured role or user)
- GM can lock touch input live
- `control` acts as `touch_user` (an account) or `touch_role: gm`
- Ping (long press or tool) and ruler (tool) for paired touch screens and for logged-in users on their own devices; a ruler is private unless shared
- Campaign setting for how rulers count diagonals and the size of a square
- A handout that does not fit scrolls, on each screen on its own
- A user's own device pans and zooms by itself; the GM can switch to moving the table
- Moved on: naming the account of a `control` screen, to `refine-touch-accounts`

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `battle-maps`: adds touch input modes on screens, pings and rulers
- `campaigns`: adds the distance setting
- `screen-views`: an operable info board scrolls a long handout
- `screen-connection`: `Ping` is a map ping instead of an echo to one screen

## Impact

- room config, campaign storage, screen WebSocket validation, client input handling
