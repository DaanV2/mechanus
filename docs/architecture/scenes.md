# Scenes & Outputs

Scenes are the core of Mechanus. The GM prepares scenes, and activating one makes the whole room follow: the table TV shows the battle map, the wall screen shows the scenery, the lights dim to candlelight and the tavern playlist starts. This document describes the target model and which parts of it exist today.

## Goals

- A **scene** records which entities are present (players, NPCs, enemies, objects).
- A scene has **variants** the GM built (time of day, weather, combat, ...) and can transition between them.
- A scene **instructs devices** what to do:
  - **Screens** show a _view_: battle map, scenery, information board, or a custom view, optionally with overlays such as an initiative tracker or the entities on screen.
  - **Lights** (Hue, Matter, Home Assistant, custom) get colour / brightness / effect instructions.
  - **Music** (Spotify, iTunes, custom) gets play / pause / volume instructions.
  - **Custom devices** get raw payloads over an event bus (MQTT or similar).

## Configuration vs. state

Everything in this model is either **configuration** or **state**, and the two are kept in separate types and separate storage.

|            | Configuration                                                                        | State                                                                                         |
| ---------- | ------------------------------------------------------------------------------------ | --------------------------------------------------------------------------------------------- |
| What       | What the GM prepared: scenes, variants, starting entities, rooms, devices            | What happened during play: active variant, revealed / removed / spawned entities, live tweaks |
| Types      | `scenes.Config`, `scenes.Variant`, `scenes.Entity`, `scenes.BattleMap`, `devices.Room`, `devices.Device` | `scenes.State`, `scenes.EntityState`                                                          |
| Stored in  | **File storage** (app config folder)                                                 | **Database** (key-value table)                                                                |
| Written by | The GM, outside of play, by hand or with the editor in the app                       | The server, when a scene is loaded, while it is played and when it is exited                  |
| Adapter    | `infrastructure/persistence/stores/scenestore.ConfigStore`                                              | `infrastructure/persistence/stores/scenestore.StateStore`                                                        |

A **loaded scene** (`scenes.Scene`) is a `Config` plus its `State`. It computes the effective instructions and entities from both and never modifies the `Config`.

State only records what differs from or adds to the configuration. That keeps the configuration the source of truth: if the GM renames an entity or tweaks a variant in the config, a saved state picks it up on the next load. Entities added to the config after a state was saved are added on load; a saved variant that no longer exists falls back to the default.

### Lifecycle

```ascii
                    file storage                                      database
              ┌──────────────────────┐                        ┌──────────────────────┐
              │ scenes/<id>.yaml     │                        │ state/scene/         │
              │ rooms/<id>.yaml      │                        │   <campaign>/<id>    │
              └──────────┬───────────┘                        └───▲──────────┬───────┘
                         │ read only                       save   │          │ restore (or none
                         ▼                                        │          ▼  → NewState(config))
  Activate(scene) ──► Config ──────────────► scenes.Load(Config, State) ──► active Scene
                                                                          │   │
                                         SetVariant / Adjust / entity ────┘   │ Activate(other) or Exit()
                                         changes mutate State only            ▼
                                                                    save State, deactivate
```

1. **Load** (`SceneService.Activate`): read the `Config` from file storage, restore its `State` from the database (or create a fresh one from the config), save it, instruct the devices.
2. **Play**: switching variants, live adjustments and entity changes only mutate the `State`, which is [saved shortly after](#saving-during-play).
3. **Exit** (activating another scene, switching campaign, or `SceneService.Exit` on shutdown): save the `State` to the database. If anything fails before the devices are told, the switch is refused and the scene stays active as it was.

#### Saving during play

So that a crash or power cut loses at most the last few seconds, the `Autosaver` saves the state of the active scene 2 seconds after a change (`Scenes.AfterLiveChange`). Further changes within that time don't postpone the save: a token that is dragged around is written once per 2 seconds, also while it keeps moving. A save that fails is logged and tried again. On shutdown the autosaver stops, and `Exit` does the last save.

### Campaigns and sessions

Scenes are authored independently of campaigns, but played by one. Every campaign has one session (`scenes.Session`) without a start or end: the scene it is playing, plus its own `State` of every scene it has visited. So two campaigns can use the same `tavern` scene without seeing each other's tokens.

- The GM picks the campaign (`SceneService.SwitchCampaign`, the switcher in the GM view). The server plays one campaign at a time; activating or resetting a scene without one is refused (`ErrNoCampaign`).
- Switching saves the active scene and resumes the other campaign's scene, instructing every device. A campaign that never activated a scene has none, and devices keep showing what they showed until one is activated (see [`handle-released-targets`](../openspec/changes/handle-released-targets/)).
- Deleting the campaign being played leaves no campaign selected.
- On startup (`AfterInitialize`) the current campaign's scene is restored and the devices are instructed again. A scene that is no longer configured is skipped, a failure is logged and never stops the server.

## Concepts

```ascii
                     configuration, shared by campaigns               configuration, per room
 ┌──────────────────────────────────────────────────────┐      ┌──────────────────────────────┐
 │ Scene config "tavern"                                │      │ Room "living room"           │
 │   entities: barkeep (npc), spy (enemy, hidden), ...  │      │                              │
 │   instructions (base):                               │      │  target   →  devices         │
 │     screens.table   → battlemap tavern (custom)      │      │  table    →  TV (screen)     │
 │     screens.wall    → scenery  tavern-day.png        │      │  wall     →  monitor (screen)│
 │                       + initiative tracker, entities │      │                              │
 │     lights.ambient  → #ffcc88 80%                    │      │  ambient  →  hue-1, hue-2    │
 │     music.music     → play spotify:playlist:tavern   │      │  music    →  spotify-speaker │
 │   variants:                                          │      │  fog      →  mqtt fog-machine│
 │     night → screens.wall, lights.ambient overridden  │      │                              │
 └──────────────────────────┬───────────────────────────┘      └───────────────┬──────────────┘
                            │ + State (variant, overrides, entities)           │
                            ▼                                                  │
                     Scene.Instructions()                                      │
                            │ NewTransition(prev, next)                        │ DevicesFor(target, kind)
                            ▼                                                  ▼
                     Transition.Changes ─────────────────────────────► SceneService.dispatch
                                                                               │ by device.Integration
                                         ┌──────────────┬──────────────┬───────┴──────┬──────────────┐
                                         ▼              ▼              ▼              ▼              ▼
                                   screen driver    hue driver    spotify driver  mqtt driver   ... driver
                                   (WebSocket)
```

| Concept          | Kind   | What it is                                                                                                                                        | Code                              |
| ---------------- | ------ | ------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------- |
| **Scene config** | config | A place or moment in the game. Starting entities, base instructions, variants, default variant. Not tied to a campaign: any campaign can use it, state is kept per campaign. | `engine/scenes.Config`            |
| **Entity**       | config | Something present in the scene: `player`, `npc`, `enemy`, `object`. Can start hidden. The GM can link it to a character during play (state).                  | `engine/scenes.Entity`            |
| **Variant**      | config | An alternative state of a scene (night, rain, combat). Overrides base instructions per target. Has free-form tags (`time_of_day: night`).         | `engine/scenes.Variant`           |
| **Instructions** | config | What every output should do, keyed by **target** per device kind (`Screens`, `Lights`, `Music`, `Custom`).                                        | `engine/scenes.Instructions`      |
| **Target**       | config | A logical output name chosen by the GM (`table`, `wall`, `ambient`, `music`). Scenes only ever talk to targets, never to physical devices.        | map keys in `Instructions`        |
| **Room**         | config | The physical setup. Lists devices and binds targets to them. The same scene can be played in a different room by changing only the bindings.      | `engine/devices.Room`             |
| **Device**       | config | A physical or virtual output with a `Kind` (`screen`, `light`, `music`, `custom`) and an `Integration` (`screen`, `hue`, `spotify`, `mqtt`, ...). | `engine/devices.Device`           |
| **Scene state**  | state  | Active variant, per-entity status (hidden / removed), spawned entities, live instruction overrides.                                               | `engine/scenes.State`             |
| **Token**        | both   | How an entity looks on a battle map: looks with art and size. See [Tokens](#tokens). | `engine/scenes.Token` |
| **Scene**        | both   | A loaded scene: config + state. Computes effective instructions and present entities.                                                             | `engine/scenes.Scene`             |
| **Transition**   | —      | What changes for the devices between two sets of instructions: full instructions, changes to send, released targets.                              | `engine/scenes.Transition`        |
| **Driver**       | —      | Infrastructure adapter that delivers an instruction to one device of its integration.                                                             | `services/scenes.OutputDriver` (port) |

### Why targets instead of devices

Scenes are prepared ahead of time and shared between sessions; hardware changes (a TV is swapped, a light is added, the game moves to another house). Keeping scenes device-agnostic means the only thing that changes is the room's bindings. A target can be bound to several devices (all lights in `ambient`), and a device can serve several targets.

A target name is shared across kinds: `table` can have a screen instruction _and_ a light instruction, and each is only sent to devices of the matching kind bound to `table`.

## Rules

### Effective instructions

<!-- go-document-it: generated from server/engine/scenes/scene.go (Scene.Instructions); edit the Go comment instead of this section -->

Instructions returns the effective instructions of the scene. It layers three sources, later ones
replacing earlier ones per target:

 1. The config's base instructions.
 2. The active variant's instructions (`State.VariantID`; empty means base only).
 3. The state's live overrides (`State.Overrides`), set by `Scene.Adjust` — e.g. the GM turning the
    music down mid-scene.

Replacement is per target and kind, not per field: an override for `lights.ambient` replaces the whole
light instruction for that target. Targets not mentioned keep the instruction from the layer below.

`Config.Resolve(variantID)` gives layers 1–2 only. Empty `variantID` → `Config.DefaultVariant`; unknown
variant → `ErrVariantNotFound`.

Switching variant (`Scene.SetVariant`) **clears the live overrides**: a variant is a deliberate change of
the whole scene's look. Choosing the variant that is already active keeps them.

During play a GM doesn't send whole instructions but an `Adjustment` (`Scene.Apply`): a light's on / off,
brightness or colour, music's play / pause or volume, or a preset of a custom target. Only the changed
fields are sent; they are laid over the target's effective instruction, and the result becomes the
override. A light or music target must already be instructed. `Scene.ClearAdjustment` drops one target's
override. An override is a copy of the whole instruction, so later edits of the other fields in the scene
file only show once it is dropped. A preset stays the target's instruction like any adjustment, so an
MQTT device gets it again when it reconnects.

### Entities

The config lists the entities present when the scene starts (`Entity.Hidden` = starts hidden). During play the state tracks, per entity ID, whether it is hidden or removed (`State.SetHidden`, `State.Remove`), and holds entities added mid-scene (`State.Spawn`). `Scene.Entities()` returns configured + spawned entities that are not removed, with their current hidden status; `Scene.VisibleEntities()` filters out hidden ones.

On battle maps, the state also holds where an entity was moved to during play (`EntityState.Position`, `State.Move`, in grid units) and a camera per screen target (`State.Cameras`, `State.SetCamera`). Only moved entities have a position: an entity without one stands where the battle map file places it, so the map stays the default. `Scene.Instructions()` gives a battle map view the positions of its visible entities (`ScreenInstruction.Positions`) and its camera (`ScreenInstruction.Camera`), both derived and never stored, like `Entities`. The screen driver draws a moved token at its state position; a visible entity the map doesn't place (a spawned one) is drawn as a placeholder on the first entity layer once it has a position. Positions and cameras must be finite and within `scenes.MaxCoordinate` grid units of the origin, zoom between `MinZoom` and `MaxZoom`.

### Tokens

An entity's art and size come from a [token](../configuration/tokens.md), never from the battle map. `Entity.Token` names a token of the scene (`Config.Tokens`) or else a shared one; `Entity.CharacterToken` names a character whose looks are stored in the database. `ConfigStore.GetSceneConfig` reads the shared tokens the scene refers to into `Config.SharedTokens`, so an active scene keeps them like the rest of its configuration. `Scene.Instructions()` resolves scene and shared tokens into `Entity.Art`; `SceneService` adds the character ones, which it reads through `CharacterLookReader` when a scene is loaded and again on `CharacterTokenChanged`. Art is derived, never stored, and part of the instruction, so a changed look re-instructs the screens. Art is relative to where its token is defined (`TokenArt.Location`), not to the scene that uses it. A token or image that is missing gives a placeholder, never a failed map.

`SceneService.PlaceCharacter` puts a character on the map (`State.Place`): a spawned `player` entity `character-<character id>` with that character token, controlled by its player. It is refused when a present entity already has that character, as its token or linked to it.

The one kind of configuration the server writes is the GM's own shared tokens: `ConfigStore.SaveToken` / `DeleteToken` change the files below `tokens/`, never a pack's. An active scene keeps what it was activated with.

### Transitions

`scenes.NewTransition(from, prev, to, next)` compares two sets of effective instructions. Scene switches, variant switches, and live adjustments are all transitions.

- `Changes` contains only instructions that are new or differ, so a variant that only changes the lights does not reload the battle map.
- `Released` lists targets that were instructed before but no longer are. `SceneService` currently ignores them. Planned in [`handle-released-targets`](../openspec/changes/handle-released-targets/design.md): screens go blank, music stops, lights and custom devices keep their last instruction, and a device can override that in the room file.
- Fading / cross-fading is part of the instruction (`LightInstruction.Fade`, `MusicInstruction.CrossFade`), so each integration handles it natively.

## Implementation

The service that runs this, the driver framework, the storage layout and how to add an integration are in [scene service and drivers](./scene-service.md).

## Outputs

### Screens — views

A `ScreenInstruction` selects a view; the client renders it. Screens are browser clients connected over the screen WebSocket (see [communication.md](./communication/README.md)).

| View        | Purpose                                                        | Typical `Asset`                 |
| ----------- | -------------------------------------------------------------- | ------------------------------- |
| `battlemap` | Tactical grid with entities, fog of war, tokens                | Mechanus' own battle map format |
| `scenery`   | Atmospheric image or video backdrop                            | image / video                   |
| `infoboard` | Titles of the campaign's journal entries and one handout       | none                            |
| `custom`    | Client component chosen by `Component`, configured by `Params` | anything                        |
| `splash`    | Title card / loading screen                                    | image                           |
| `blank`     | Black screen                                                   | —                               |

**Battle maps** use a custom, Mechanus-specific format rather than an existing VTT format, so the map can carry everything the battle map view needs. A battle map is grid settings plus an ordered list of typed layers: v0 has image layers and entity layers (including instance groups — one asset drawn at many positions); walls, lights, sound and other layer kinds are added when the feature that uses them lands. Importers for other formats convert into it rather than being rendered directly: `mechanus maps import` turns a Universal VTT file into a map and its image (`application.MapImportService`, reading with `infrastructure/vttrpg/uvtt`, see [battle-maps.md](../configuration/battle-maps.md#importing-maps)), leaving out what the format can't hold yet. The map is configuration; anything that moves during play (token positions, revealed fog) belongs in state.

A map is its own file in the scene's folder, named by the instruction's `Asset` (`maps/cave.map.json`) and described in [battle-maps.md](../configuration/battle-maps.md). Any other `Asset` is shown as one image under a default grid. Entity layers place the scene's entities by ID: `Scene.Instructions()` fills `ScreenInstruction.Entities` with the visible entities of a battle map view, and the screen driver only sends placements of those, so hidden entities never reach a screen. This makes revealing an entity an ordinary transition that re-instructs only the battle map screens. `Entities` is derived and never stored.

**Info boards** show the [journal](../journal.md) of the [campaign being played](#campaigns-and-sessions): the titles of the entries that are not hidden, and one handout (title, text, image), never notes. The handout is the entry the instruction names with `Handout`, or the one the GM picked during play (`State.Handout`, dropped on a variant switch). The `Composer` reads the journal through the `journals.Reader` port and fills `ScreenInstruction.InfoBoard`, derived and never stored like a battle map's `Entities`. A change of the journal (`Journals.AfterChange` of the event bus) runs `SceneService.Refresh`, which re-instructs only the info boards. Deleting the campaign empties them. When the journal can't be read the boards are emptied, as what they showed may have been hidden since. Nothing scrolls: text that doesn't fit the screen is cut off.

#### Overlays

Any view can carry `Overlays`: widgets drawn on top of it. This lets a scenery screen also show the initiative tracker, or portraits of the entities in the scene, without needing a dedicated view per combination.

| Overlay      | Purpose                                                        |
| ------------ | -------------------------------------------------------------- |
| `initiative` | Initiative / turn order tracker                                |
| `entities`   | Names / portraits of the scene's visible (non-hidden) entities |
| `custom`     | Client component chosen by `Component`, configured by `Params` |

Overlays are part of the screen instruction, so a variant (e.g. `combat`) can add the initiative tracker to the wall screen by overriding that target's instruction, and only that screen is re-instructed.

The `infrastructure/transport/screens` package (`ScreenHandler`, `ScreenManager`, `state.ScreenState`) is the transport for the `screen` integration: the screen driver (`infrastructure/outputs/screen`) translates a `ScreenInstruction` into `ScreenState` and broadcasts it to the screen's listeners. There is one `ScreenHandler` per screen device, so the WebSocket `screenId` is the device ID and routing by role or device is answered by the room's bindings.

### Lights

`LightInstruction`: `On`, `Color` (hex), `Brightness` (0–1), `Effect` (integration specific, e.g. `candle`), `Fade`. Off, or brightness 0, turns the light off; no colour keeps the light's colour; no effect stops a running one.

What a light can do differs, so each has a list of capabilities and only gets what it supports (see [light providers](./scene-service.md#light-providers)). The integrations are [Philips Hue](../configuration/integrations/philips-hue.md) and the [virtual lights](../configuration/integrations/virtual-lights.md). Planned: Matter, Home Assistant, custom.

### Music

`MusicInstruction`: `Action` (`play`/`pause`/`stop`), `Source` (integration specific URI, e.g. `spotify:playlist:...`), `Volume` (0–1), `Shuffle`, `Loop`, `CrossFade`. Planned integrations: Spotify, iTunes / Apple Music, custom.

### Custom devices

`CustomInstruction`: an opaque JSON `Payload` per target, passed through untouched. Intended for MQTT first (fog machines, rumble packs, Arduino props), but any event bus can implement a driver.

The MQTT driver (`infrastructure/outputs/mqtt`, set up in [configuration/integrations/mqtt.md](../configuration/integrations/mqtt.md)) publishes each custom instruction, retained, to the device's topic (default `mechanus/devices/<device-id>/set`), announces scene changes on `mechanus/events/scene` and its availability on `mechanus/status`. Topics, payloads and reconnect behaviour are in [communication/mqtt.md](./communication/mqtt.md). The retained message of a released target stays on the broker until `Transition.Released` is handled.

## Status

**Implemented**: the domain model above with the config / state split, variant resolution, live overrides, info boards showing the campaign journal with a handout the GM picks (`SetHandout`, from the journal page), entity status tracking, transition change detection, `SceneService` with persistence on load, [during play](#saving-during-play) and on exit, `scenestore` adapters for file storage and the database, and tests for each. `SceneService` is wired in `components` with the instance's single room (`rooms/room.yaml`, `scenestore.RoomID`; a missing room file is an empty room) saves the active scene on `BeforeShutdown` and restores it on startup. Scene state is kept per campaign, with one [session](#campaigns-and-sessions) each. Paired devices (`application.DeviceService`) are registered in the database and can be bound to a target, those bindings are merged into the room when it is read. Battle map format v0 (`scenes.BattleMap`, [battle-maps.md](../configuration/battle-maps.md)) with an example scene in `docs/examples/battlemap`. The screen driver (`infrastructure/outputs/screen`) turns a `ScreenInstruction` into screen state (view, asset URL, and for battle maps the grid settings, layers, visible entities and instance groups) and pushes it to the device's screen; screens are keyed by device ID. The client draws it with the layer system in `client/src/lib/2d/layers`. `scenes/v1.SceneService` (ConnectRPC) lists scenes, activates them, switches variant, returns the active scene with its entities, and reveals / hides / spawns / removes / moves entities resets a scene to its config, and adjusts lights, music and custom presets live (`Adjust`, `ClearAdjustment`); the GM view (`/views/game-master/`) has the light, music and preset controls, the entity controls and a reset button per scene. Fog of war over battle maps, revealed by the GM from the screen, is kept in the scene state and filtered per connection. Token positions and a camera per target are kept in the scene state, and screens send token moves, pans and zooms over the screen WebSocket ([communication.md](./communication/websocket.md#supported-client-messages)), which are validated and sent to the screens of the scene without reloading the map. Scene and shared assets are served under `/assets/` with a content hash (`infrastructure/assets`), and the images and videos among them can be uploaded, listed, renamed and deleted (`assets/v1.AssetService` and an HTTP upload, see [communication.md](./communication/assets.md)) in the asset browser (`/views/game-master/assets/`). The GM creates and edits scenes and the room in the app (`scenes/v1.AuthoringService`, `/views/game-master/scene/` and `/room/`), which writes and deletes the config files and previews a scene without instructing any device. [Content packs](./scene-service.md#content-packs) add scenes and shared assets from drop-in folders, marked with the pack in the GM view and the asset browser; and shared [tokens](#tokens). Characters can be placed on the map (`SceneService.PlaceCharacter`), players upload images for and edit their character's token on the campaign page, and GMs edit shared tokens (`tokens/v1.TokenService`, `/views/game-master/tokens/`). The [driver framework](./scene-service.md#driver-framework) is in place with integration config sets and `devices.Monitor` (device statuses in the GM view), the MQTT driver (`infrastructure/outputs/mqtt`) delivers custom instructions, scene events and availability, and the light driver (`application/services/lights`) brings light instructions to the lights of a provider: Philips Hue (`infrastructure/outputs/hue`) or the virtual ones. Third party software follows the game, changes the scene and messages the GM over the [event API](../api/events.md).

**Not implemented yet**:

- Battle map play: walls and other layer kinds ([M3](../openspec/README.md#m3--live-play-on-the-battle-map)). Only a GM can use the scene API; other users move only the tokens they control; paired devices do what their `touch` setting allows. A spawned entity without a position isn't drawn until it is moved.
- The `initiative` and `custom` overlays, and the `entities` overlay on views other than the battle map.
- Authoring: Images and videos can be managed in the app, and `mechanus maps import` adds battle maps from Universal VTT files and from Dungeondraft's own map files, the latter drawn with textures that `mechanus maps import-assets` copies from an installed Dungeondraft.
- No drivers other than the screen, MQTT, Philips Hue and virtual light drivers: Matter, Home Assistant, Spotify, iTunes.
- Listing an integration's lights in the app ([`add-light-picker`](../openspec/changes/add-light-picker/)).
- Device statuses are polled by the GM view, not pushed when a device drops out.
- Handling of `Transition.Released`.

## Open questions

- Should variants be able to add / remove / reveal entities (an ambush at night), or only change outputs?
- Should transitions between specific variants be restricted or have their own timing, or is per-instruction fade enough?
- Player views: does a player's personal screen get a target per player, or a role-based view derived from the battle map?
- Should old states be kept per session? (A scene's state can be reset to its config with `Reset`; only the latest state per campaign is kept.)
