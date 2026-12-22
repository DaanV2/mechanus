# Proposal

## Why

Milestone M3 (Live play on the battle map). A room screen should be able to show what the players know and a handout to look at.

## What Changes

- Screens draw the `infoboard` view: the campaign's visible journal entries and one handout
- A scene file can name the handout to show, and the GM can pick another one during play
- The initiative order moves to `add-game-primitives`, which builds initiative tracking

Builds on the `campaign-journal` capability.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `screen-views`: adds the info board view

## Impact

- scene instructions and state, `scenes/v1` and `screens/v1` proto, screen driver, client renderer, journal page
