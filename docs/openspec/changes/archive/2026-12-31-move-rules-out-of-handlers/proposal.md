# Proposal

## Why

Parking lot (no milestone). Some gRPC handlers hold business rules that belong in `application` or `engine`: the limits of journal texts, which roles a user can have, the login with its attempt limiter, and which art a character can use. The shared tokens skip `application` entirely: their handler uses the types and errors of `scenestore`. The HTTP upload of character images depends on a gRPC handler and translates its connect errors back to HTTP.

## What Changes

- Move these rules to the matching services, which return plain errors that the handlers translate
- Shared tokens go through `application`, with their types, errors and validation in `engine/scenes`
- The check on who may use a character or campaign has one place, used by both the gRPC handlers and the HTTP upload
- Permission checks stay in the entry function of the handlers, see docs/architecture/authentication.md
- No behaviour change: the same error codes, login timing and logs

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None.

## Impact

- server/infrastructure/transport/grpc: journal, characters, users, login, tokens, scenes, assets and authoring handlers
- server/infrastructure/transport/http/asset_upload.go, server/infrastructure/persistence/stores/scenestore
- server/application, server/engine/scenes
