# Proposal

## Why

Milestone M2 (Scene authoring). Scenes, images and tokens made by someone else have to be merged by hand into the GM's own folders, where names can clash. A pack should be something to drop in. Asked for while settling where shared tokens are stored (`add-token-definitions`).

## What Changes

- A pack is one folder, `packs/<pack id>/`, with its own `scenes/`, `tokens/` and `shared/` folders. Adding or deleting the folder adds or removes the pack
- The ID of a resource in a pack is the pack ID plus its own ID, so packs never clash with each other or with the GM's own files

## Capabilities

### New Capabilities

- `content-packs`: folders of scenes, tokens and shared assets that can be dropped in

### Modified Capabilities

None.

## Impact

- scene config store, scene IDs and everything keyed by them (scene state, asset URLs, API validation), asset resolving and listing
- Tokens in packs follow once `add-token-definitions` adds them
