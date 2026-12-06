# Design

## Context

`add-map-import` cuts the terrain splat map (4 texture weights per quarter cell, `world.levels.0.terrain.splat`) into outlines per texture and draws them with hard edges. See its design.md.

## Open Questions

- How the weights reach the client: one grayscale mask image per texture (an asset written next to the map), or a polygon layer kind with soft edges
- Whether `smooth_blending` and `expand_slots` of the terrain settings change the blend
