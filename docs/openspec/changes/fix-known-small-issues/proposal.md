# Proposal

## Why

Parking lot (no milestone). Small problems noted in pull requests and not fixed there.

## What Changes

- Asset uploads work in the development setup: the root `docker-compose.yaml` mounts the example folders read-only (from #579)
- `just client lint` leaves the generated `client/src/proto/` files alone: eslint `--fix` strips their `/* eslint-disable */` header (from #561)
- The nav bar shows "Login" on `/users/invites/` while logged in; seen once, not yet reproduced (from #569)
- Unused storage code is removed, or gets a user (found while sharing the JSON conversion code): `state.ScreenStorage`, `storage.FileStorage` (whose `Delete` also reports success only when it failed) and the client's `getItem` / `setItem` on `Cookie`, `LocalStorage` and `SessionStorage`. The docs say screen state is kept in the `screens/` state folder, but nothing writes it
- The server exits with an error when it cannot listen (port in use, bad certificate); today it logs it and keeps running without serving (found while adding observability)
- Concurrent changes on SQLite don't fail with "database is locked": with several Playwright workers, creating a campaign answered `internal` with `SQLITE_BUSY` (found while extending observability)
- The web client works on another port than 8080: `GRPC_PORT` in `client/src/lib/config/urls.ts` is hardcoded, so with another `server.port` it calls the wrong server (found while extending observability)
- A failed call is logged once: some campaign and user handlers log an internal error that the logging interceptor logs again (found while merging the GM role)

- The Playwright test of taking a player's control of a token away fails now and then on CI: after the refused move the player's map is panned (found while saving state during play)
- The Playwright test for a wrong pairing code failed once in a full run and passed when run alone (found while adding fog of war)
- The Playwright test creating an account with roles failed once in a full run and passed in the next (found while adding fog of war)
- The Playwright test of a player managing characters timed out once on Firefox in a parallel run and passed when run alone (found while adding the info board)
- The Playwright test of a player leaving a campaign timed out once on WebKit in a parallel run and passed five times when run alone (found while adding the info board)
- The Playwright test of a revoked session failed once on Mobile Safari in a parallel run and passed when repeated alone (found while adding the business rule tests)

- The Playwright test `a device can be bound to a target` reloads the page before the bind request is answered, which cancels it: it failed three times in a row in a local Chromium run. In the same parallel run `a revoked invite can't be used` timed out once and passed with one worker (found while adding content packs)
- Full local Playwright runs fail a few tests that pass when repeated alone: 4 of 343 in one run with the shared helpers, 17 in the run before them (found while refactoring the Playwright tests)
- The Go component tests repeat their setup: each handler test wraps its RPCs in closures of its own, and builds user contexts with `withUser`, `claimsOf` and the like. Move what is shared to `server/tests/util` (found while refactoring the Playwright tests)

- The `campaign_id` of a scene file is read by nothing since info boards follow the campaign being played: remove it from `scenes.Config`, the scene file format and its docs (found while merging the campaign journal with campaign sessions)
- `npm run check` reports Svelte deprecation warnings in the client and the docs site: `{@const}`, a component in legacy mode and a `class:` directive (found while moving to SvelteKit 3)
- The admin account is created on start when there are users but no admin among them: `UserRepository.Find` ignores the roles in its query, so any user counts as an admin (found while testing `CheckAdminAcount`)
- The battle map screenshot tests run close to the 30 second limit on CI, as the screen redraws an unchanged map every frame (found while refactoring the Playwright tests)
- `mechanus config save`, and the config file written on a first start, hold secrets set by environment variable, such as the MQTT and admin passwords, the Hue app key and the database DSN, as plain text (found while planning secret storage)
- A press right after the map is rebuilt misses the token and pans the map (found while saving scene state during play)
- A screen state that arrives during a drag or pan drops the gesture (found while fixing the press right after a rebuild)

- The invite link and its QR code use the address the page was opened on, so one made on the server machine says `localhost` and works on no other device (found while adding the connect-a-device addresses)

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None.

## Impact

- docker-compose.yaml, client/eslint.config.js, client nav bar
- server screen and file storage, client storage wrappers, docs on stored state
- server/infrastructure/transport/http/servers, server/cmd/server.go
- server/infrastructure/persistence, client/src/lib/config
