# Proposal

## Why

Parking lot (no milestone). Small problems noted in pull requests and not fixed there.

## What Changes

- Asset uploads work in the development setup: the root `docker-compose.yaml` mounts the example folders read-only (from #579)
- `just client lint` leaves the generated `client/src/proto/` files alone: eslint `--fix` strips their `/* eslint-disable */` header (from #561)
- The nav bar shows "Login" on `/users/invites/` while logged in; seen once, not yet reproduced (from #569)

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None.

## Impact

- docker-compose.yaml, client/eslint.config.js, client nav bar
