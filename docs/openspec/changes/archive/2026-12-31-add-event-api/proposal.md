# Proposal

## Why

Milestone M4 (The room comes alive). External software (stream overlays, home automation, custom props) should be able
to follow what happens in the game and act on it without MQTT.

## What Changes

- JSON WebSocket event API, fed by the event bus
- Admin-created, revocable, scoped API tokens (JWT + JTI) that expire within 2 years
- Clients receive events, change the scene and send messages to the GM
- The GM sees those messages as a popup and in a feed

## Capabilities

### New Capabilities

- `event-api`: the third-party event WebSocket and its API tokens

### Modified Capabilities

None.

## Impact

- new WebSocket route, token model and admin page, message feed on the GM page, docs/api/
