# Design

## Context

- A screen has one state, sent alike to every connection on it (`screens.ScreenHandler`). A GM looking at a screen receives what the TV receives: there is no per-viewer filtering, and hidden entities reach no screen at all.
- The GM view (`/views/game-master`) has no map. The only place a battle map is drawn is a screen (`/views/devices`).
- Token and camera changes skip the full transition through `application.BattleMapDriver`, so a map is not reloaded for them.
- Fog hides entities, not the map: screens load the map's images from the asset URLs, so a modified client can read them.

## Constraints on the implementation

- `MoveEntity` sends only the moved token to screens. A move into or out of fog must not leak the token, and must make it appear when it leaves the fog.
- Revealing and hiding should reach screens through `BattleMapDriver`, like camera and token changes, instead of reloading the map.
- `add-player-view` builds on this change: it derives a per-player view without hidden or fogged entities.

## Decisions

None yet; settle them with the user before building.

## Open Questions

- Where does the GM reveal, and how do they see what is under the fog: a map in the GM view, or the GM's own connection to a screen receiving the unfiltered state?
- What shape is a revealed area: grid cells, or free rectangles / polygons?
- Is a map fogged by default? Is that authored in the map file, or switched on by the GM during play?
- Variants swap maps: is the revealed area kept per map file, or shared by the scene?
- Is an entity larger than one cell in fog while any, or only all, of its cells are unrevealed? Are player tokens ever hidden by fog?
