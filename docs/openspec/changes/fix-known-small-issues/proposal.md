# Proposal

## Why

Parking lot (no milestone). Small problems noted in pull requests and not fixed there.

## What Changes

- Asset uploads work in the development setup: the root `docker-compose.yaml` mounts the example folders read-only (from #579)
- `just client lint` leaves the generated `client/src/proto/` files alone: eslint `--fix` strips their `/* eslint-disable */` header (from #561)
- The nav bar shows "Login" on `/users/invites/` while logged in; seen once, not yet reproduced (from #569)
- Unused storage code is removed, or gets a user (found while sharing the JSON conversion code): `state.ScreenStorage`, `storage.FileStorage` (whose `Delete` also reports success only when it failed) and the client's `getItem` / `setItem` on `Cookie`, `LocalStorage` and `SessionStorage`. The docs say screen state is kept in the `screens/` state folder, but nothing writes it
- The server exits with an error when it cannot listen (port in use, bad certificate); today it logs it and keeps running without serving (found while adding observability)
- The web client follows the server's port: it always calls port 8080 (`client/src/lib/config/urls.ts`), so with another `SERVER_PORT` it talks to nothing, or to another server (found while adding the GM role)

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None.

## Impact

- docker-compose.yaml, client/eslint.config.js, client nav bar
- server screen and file storage, client storage wrappers, docs on stored state
- server/infrastructure/servers, server/cmd/server.go
