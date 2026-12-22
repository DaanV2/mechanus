# Proposal

## Why

Milestone M2 (Scene authoring). The scene editor (`add-scene-editor`) keeps every field of a file but has no controls for some of them, so a GM still needs to edit files by hand for those.

## What Changes

- Controls for presets, variant tags, light effect and fade, music shuffle, loop and cross fade, screen params, component, handout and custom overlays
- Pick an entity's token (scene, shared or character) and edit the scene's own tokens, which the editor keeps but has no controls for
- Delete a scene from the app
- Pick assets from the scene's and shared folders instead of typing the reference
- Warn before leaving the editor with unsaved changes

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `scene-authoring`: every authored field can be edited, and scenes can be deleted

## Impact

- A delete RPC on `AuthoringService`
- GM client editor pages
