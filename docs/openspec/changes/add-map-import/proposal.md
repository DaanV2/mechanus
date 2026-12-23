# Proposal

## Why

Milestone M2 (Scene authoring). GMs already have maps made in other tools. `mechanus maps import` is a stub today.

## What Changes

- Import Universal VTT (`.dd2vtt`) files into a battle map
- Port the default textures of an installed Dungeondraft into the shared assets (`mechanus maps import-assets`)
- Import Dungeondraft maps from Dungeondraft's own format as layers over those textures, importing in full but exiting with an error and a hint when textures are missing
- Extend the battle map format and the client with tiled polygon layers, textured path layers and instance scale, mirroring and tint
- Implement the `mechanus maps import` command

## Capabilities

### New Capabilities

- `map-import`: converting maps from other tools into Mechanus battle maps

### Modified Capabilities

- `battle-maps`: adds `polygon` and `path` layers and instance scale, mirroring and tint

## Impact

- `server/cmd` maps commands (`import`, `import-assets`)
- battle map model, screen driver and the Pixi renderer in `client`
- `docs/configuration/battle-maps.md`
- map import use case in `server/application/services/mapimport`, wired in `server/components`
- map readers, texture port (Godot PCK / stex) and battle map writer in `server/infrastructure`
