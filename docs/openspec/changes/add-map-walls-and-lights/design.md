# Design

## Context

The parser in `server/infrastructure/vttrpg/uvtt` already reads walls (`line_of_sight`, `objects_line_of_sight`), doors and windows (`portals`), lights and ambient light. The conversion reports them as left out.

## Decisions

- Layer kinds are added with the feature that needs them (see docs/architecture/scenes.md), so this change waits for that feature

## Open Questions

- Which feature uses the data first (for example fog of war or line of sight), and which milestone does this then belong to?
- What do screens receive? Walls and lights can reveal parts of a map that players haven't seen
- Is door state (open or closed) authored configuration only, or also scene state that changes during play?
