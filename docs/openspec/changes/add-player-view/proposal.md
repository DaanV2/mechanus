# Proposal

## Why

Milestone M3 (Live play on the battle map). Players need their own screen showing only what their character may see.

## What Changes

- Player view derived server-side per user from battle map state
- Decide whether fogged parts of the map image are kept from screens: fog of war only withholds tokens, every screen still loads the whole image (left from `add-fog-of-war`)
- Decide whether shared assets are kept from players: a hidden journal entry's image address is not sent, but anyone who knows or guesses it can load the file (left from `add-campaign-journal`)
- Hidden and fogged entities are never sent; camera follows their character
- A scene's `players` target can override the derived view for special moments

## Capabilities

### New Capabilities

- `player-view`: the per-player screen and its visibility rules

### Modified Capabilities

None.

## Impact

- screen driver, client player route, scene targets
