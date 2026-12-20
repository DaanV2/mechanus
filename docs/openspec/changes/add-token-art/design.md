# Design

## Context

A battle map file places art per entity ID; the state only holds hidden, removed and position per entity. An entity the map doesn't place is drawn as a placeholder.

## Decisions

- Builds on `add-token-definitions`: prepared looks (a bear for the druid) are part of the token, not of the scene's entity
- The GM picks one of the token's looks, or any other image from the scene's or the shared assets, for what wasn't prepared
- A look brings its own size. With another image the GM can set a size in grid units; without one the token keeps its current size
- The choice is kept on a variant switch, like a moved position, until the GM changes it or resets the scene
