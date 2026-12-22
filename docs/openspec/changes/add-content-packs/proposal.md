# Proposal

## Why

Milestone M2 (Scene authoring). Scenes, images and tokens made by someone else have to be merged by hand into the GM's own folders, where names can clash. A pack should be something to drop in. Asked for while settling where shared tokens are stored (`add-token-definitions`).

## What Changes

- A pack is one folder, `packs/<pack id>/`, with its own `scenes/` and `shared/` folders. Adding or deleting the folder adds or removes the pack
- The ID of a resource in a pack is `<pack id>:<id>`, so packs never clash with each other or with the GM's own files
- The assets of a pack can be listed, uploaded, renamed and deleted like the GM's own, and the GM view shows which pack a scene or asset comes from
- Tokens in packs are left to `add-token-definitions`

## Capabilities

### New Capabilities

- `content-packs`: folders of scenes and shared assets that can be dropped in

### Modified Capabilities

- `asset-management`: the assets of packs are managed too, and references and paths stay inside their pack
- `scene-config-files`: scene files are also read from packs

## Impact

- scene config store, scene IDs and everything keyed by them (scene state, asset URLs), asset resolving, serving, listing and changing
- `assets` and `scenes` protos (a `pack` field), GM view and asset browser
