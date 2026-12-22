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

Settled with the user on 2026-12-20.

- **GM view of fog**: on the battle map screen itself. A GM connection gets see-through fog and the fog controls; every other connection (paired devices, players) gets solid fog. The server decides per connection what it sends, so fogged tokens and room outlines never reach a non-GM.
- **Shape**: polygons in grid units. Rooms are authored in the map file (`rooms`) and revealed with a click; the GM also draws polygons during play. The state keeps an ordered list of reveal / hide shapes, the last one covering a point wins. A clicked room is stored as its polygon, not its ID, as maps swap under one fog.
- **Default**: every map starts clear; only the GM switches fog on. It then covers the whole map until shapes reveal it.
- **Variants**: one fog per scene, shared by all variants and maps.
- **Tokens**: a token whose center is fogged isn't sent, unless a player controls it (`controlled_by` is not empty). Those are drawn above the fog.
- **Updates**: fog changes reach screens through `application.BattleMapDriver`, so the map isn't reloaded.
