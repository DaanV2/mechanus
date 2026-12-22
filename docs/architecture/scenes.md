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
| Written by | The GM / tooling, outside of play. The server only reads it.                         | The server, when a scene is loaded and when it is exited                                      |
| Adapter    | `infrastructure/scenestore.ConfigStore`                                              | `infrastructure/scenestore.StateStore`                                                        |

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
2. **Play**: switching variants, live adjustments and entity changes only mutate the `State`.
3. **Exit** (activating another scene, switching campaign, or `SceneService.Exit` on shutdown): save the `State` to the database. If saving fails, the switch is aborted so no state is lost.

### Campaigns and sessions

Scenes are authored independently of campaigns, but played by one. Every campaign has one session (`scenes.Session`) without a start or end: the scene it is playing, plus its own `State` of every scene it has visited. So two campaigns can use the same `tavern` scene without seeing each other's tokens.

- The GM picks the campaign (`SceneService.SwitchCampaign`, the switcher in the GM view). The server plays one campaign at a time; activating or resetting a scene without one is refused (`ErrNoCampaign`).
- Switching saves the active scene and resumes the other campaign's scene, instructing every device. A campaign that never activated a scene has none, and devices keep showing what they showed until one is activated (see [`handle-released-targets`](../openspec/changes/handle-released-targets/)).
- Deleting the campaign being played leaves no campaign selected.
- On startup (`AfterInitialize`) the current campaign's scene is restored and the devices are instructed again. A scene that is no longer configured is skipped, a failure is logged and never stops the server.

State is saved when a scene is loaded and exited, not on every change: a server that stops without shutting down keeps the state from when the scene was loaded.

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
| **Driver**       | —      | Infrastructure adapter that delivers an instruction to one device of its integration.                                                             | `application.OutputDriver` (port) |

### Why targets instead of devices

Scenes are prepared ahead of time and shared between sessions; hardware changes (a TV is swapped, a light is added, the game moves to another house). Keeping scenes device-agnostic means the only thing that changes is the room's bindings. A target can be bound to several devices (all lights in `ambient`), and a device can serve several targets.

A target name is shared across kinds: `table` can have a screen instruction _and_ a light instruction, and each is only sent to devices of the matching kind bound to `table`.

## Rules

### Effective instructions

`Scene.Instructions()` layers three sources, later ones replacing earlier ones per target:

1. The config's base instructions.
2. The active variant's instructions (`State.VariantID`; empty means base only).
3. The state's live overrides (`State.Overrides`), set by `Scene.Adjust` — e.g. the GM turning the music down mid-scene.

Replacement is per target and kind, not per field: an override for `lights.ambient` replaces the whole light instruction for that target. Targets not mentioned keep the instruction from the layer below.

`Config.Resolve(variantID)` gives layers 1–2 only. Empty `variantID` → `Config.DefaultVariant`; unknown variant → `ErrVariantNotFound`.

Switching variant (`Scene.SetVariant`) **clears the live overrides**: a variant is a deliberate change of the whole scene's look. Choosing the variant that is already active keeps them.

During play a GM doesn't send whole instructions but an `Adjustment` (`Scene.Apply`): a light's on / off, brightness or colour, music's play / pause or volume, or a preset of a custom target. Only the changed fields are sent; they are laid over the target's effective instruction, and the result becomes the override. A light or music target must already be instructed. `Scene.ClearAdjustment` drops one target's override. An override is a copy of the whole instruction, so later edits of the other fields in the scene file only show once it is dropped. A preset stays the target's instruction like any adjustment, so an MQTT device gets it again when it reconnects.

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

### SceneService

`application.SceneService` owns the active scene and talks to the stores through ports:

| Port               | Backed by    | Used for                                          |
| ------------------ | ------------ | ------------------------------------------------- |
| `SceneConfigStore` | file storage | `GetSceneConfig(sceneID)`                         |
| `RoomConfigStore`  | file storage, plus the bindings of paired devices (`DeviceService.Room`) | `CurrentRoom()` — devices and target bindings     |
| `SceneStateStore`  | database     | `LoadSceneState` / `SaveSceneState` per campaign and scene, and the `SessionStore`: current campaign and `LoadSession` / `SaveSession` |
| `OutputDriver`     | integrations | `Apply(scene, target, device, instruction)`, one per integration |
| `SceneListener`    | integrations | `SceneChanged(transition)`, told about scene and variant switches (optional) |

| Method                         | Effect                                                                  |
| ------------------------------ | ----------------------------------------------------------------------- |
| `SwitchCampaign(campaignID)`   | Save and leave the active scene, resume the campaign's scene (see [Campaigns and sessions](#campaigns-and-sessions)). |
| `Activate(sceneID, variantID)` | Load (see [Lifecycle](#lifecycle)). Same scene → only switches variant. |
| `SetVariant(variantID)`        | Switch variant of the active scene, clears live overrides.              |
| `Adjust(overrides)`            | Apply whole instructions as live overrides to the active scene.                               |
| `ApplyAdjustment(adjustment)` | Change one target of the active scene, keeping the rest of its instruction. |
| `ClearAdjustment(kind, target)` | Drop one target's live override. |
| `Exit()`                       | Save state, deactivate. Intended for `BeforeShutdown`.                  |
| `Active()`                     | Active scene + variant.                                                 |
| `SetEntityHidden` / `SpawnEntity` / `RemoveEntity` | GM entity controls on the active scene; a transition, so only battle map screens are re-instructed and hidden entities are never sent. |
| `SetEntityCharacter(entityID, characterID, ownerID)` | Link an entity to a character, or unlink it, kept in the state. The character's player gets control of the entity. |
| `SetEntityControllers` / `SetMovementLock` | Who besides the GM may move an entity, and freezing all player movement. `MoveControlledEntity` enforces both for players. |
| `SetLayerGroup(group, visible)` / `ActiveLayerGroups()` | Show or hide a group of battle map layers (`State.LayerGroups`, handed to the screen as `ScreenInstruction.LayerGroups`); the groups and whether each is drawn come from the map file, read through the optional `LayerGrouper` of the battle map driver. |
| `MoveEntity(entityID, position)` | Store the position; screens showing a battle map get just the token through the `BattleMapDriver`. The first move of an entity re-instructs them instead, as the map may not draw it yet. Hidden entities are moved silently. |
| `SetCamera(deviceID, camera)`  | Set the camera of the battle map targets the device shows; every device bound to those targets follows through the `BattleMapDriver`. |
| `SetFogEnabled` / `AddFogShape` / `ResetFog` | Fog of war (`State.Fog`, handed to the screen as `ScreenInstruction.Fog`): polygons applied in order, shared by all variants. Sent through the `BattleMapDriver`, so the map isn't reloaded. The screen filters fogged tokens per connection, see [websocket.md](communication/websocket.md). |
| `ActiveEntities()`             | Entities present in the active scene, hidden ones included, with their state position. |
| `Reset(sceneID)`               | Replace a scene's state with a fresh one from its config and save it. The active scene is reset in place and every device re-instructed, like a fresh activation; another scene picks it up on its next activation. |

Token and camera moves skip the full transition: an optional `BattleMapDriver` per integration (`SceneService.AddBattleMapDriver`, the screen driver for `screen`) applies them to a device in place, so dragging a token doesn't reload the map. Errors from devices that could not be told wrap `ErrDeviceUpdate`; the change happened regardless.

Each change computes a transition and dispatches `Changes`: for every changed instruction, find the devices bound to its target with the matching kind and hand each to the driver registered for `device.Integration`. Devices are instructed concurrently, each device getting its instructions in order, so a slow or unreachable device does not hold up the others. Device errors (including `ErrNoDriver`) are joined and returned; the scene is active regardless.

### Driver framework

Everything an integration needs is the same for screens, lights, music and custom devices:

| Need                        | How                                                                                                                                                  | Code                                        |
| --------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------- |
| Deliver an instruction      | `OutputDriver.Apply`: type-switch on the instruction, must be safe for concurrent use and return when `ctx` is done                                   | `application.OutputDriver`                  |
| Per-device settings         | `Device.Config` from the room file (light ID, entity ID, topic, speaker, ...)                                                                        | `devices.Device`                            |
| Global settings and secrets | A Viper config set `integrations.<integration>` next to the driver, an empty address / credential disables the integration                          | `infrastructure/outputs/<integration>`      |
| A shared connection         | Optional `lifecycle` hooks on the driver: connect in `AfterInitialize` without waiting for it, close in `AfterShutDown`                              | `infrastructure/lifecycle`                  |
| Health per device           | `DeviceMonitor.Track` records the outcome of every instruction. A driver that knows better implements `DeviceChecker`, whose answer is authoritative | `application.DeviceMonitor`, `devices.Status` |
| A time limit                | `DeviceMonitor.Track` gives every instruction at most `integrations.apply-timeout`                                                                   | `application.DeviceMonitor`                 |
| Reacting to scene changes   | Optional `SceneListener`, added with `SceneService.AddListener`                                                                                      | `application.SceneListener`                 |

`DeviceMonitor.Statuses` returns `unknown`, `online` or `offline` with a reason for every device in the room. A device whose integration is not configured is `offline` with `ErrNoDriver`. Status is runtime information and is not stored. Each status also carries the device's name, kind and the targets it is bound to. The screen driver checks a screen device by its connection: `online` while the device itself has its screen open (a user looking at the same screen doesn't count), otherwise `offline` with `screen.ErrNotConnected`. The GM reads the statuses through `SceneService.ListDeviceStatuses` (`scenes/v1`), shown in the GM view's Devices table, refreshed after every scene change and every 10 seconds.

How the planned integrations fit, none of them built yet (`DeviceMonitor`'s tests run fake light and music drivers through the real `SceneService` to prove this):

| Integration    | Instruction        | `Device.Config`    | Config set                 | `CheckDevice`                  |
| -------------- | ------------------ | ------------------ | -------------------------- | ------------------------------ |
| Philips Hue    | `LightInstruction` | light / group ID   | `integrations.hue`         | bridge up, light reachable     |
| Home Assistant | `LightInstruction` | entity ID          | `integrations.homeassistant` | connected, entity available  |
| Spotify        | `MusicInstruction` | speaker ID         | `integrations.spotify`     | token valid, speaker available |

Not covered by the framework: the Spotify OAuth flow on a LAN-only server is still an open question (see [`add-spotify-music-driver`](../openspec/changes/add-spotify-music-driver/design.md)), and Matter commissioning would need its own setup flow.

## Storage layout

`infrastructure/scenestore` reads configuration with `infrastructure/configfile` and keeps state with the generic `infrastructure/storage` providers:

| Data          | Provider                                     | Location                                  |
| ------------- | -------------------------------------------- | ----------------------------------------- |
| Scene configs | `scenestore.ConfigStore` (YAML / JSON)       | `<app config dir>/scenes/<scene id>.yaml`, or `packs/<pack id>/scenes/<scene id>.yaml` |
| Shared tokens | `scenestore.ConfigStore` (YAML / JSON)       | `<app config dir>/tokens/**/<token id>.yaml`, or `packs/<pack id>/tokens/**` |
| Rooms         | `scenestore.ConfigStore` (YAML / JSON)       | `<app config dir>/rooms/<room id>.yaml`   |
| Battle maps   | `assets.Store.Open`, read by the screen driver | `<app config dir>/scenes/<scene id>/.../*.map.json` |
| Scene states  | `NamedDBStorage(db, "scene")`                | `key_values` row `state/scene/<campaign id>/<scene id>` |
| Sessions      | `NamedDBStorage(db, "session")`              | `key_values` row `state/session/<campaign id>` |
| Current campaign | `NamedDBStorage(db, "campaign")`          | `key_values` row `state/campaign/current` |

Config files are YAML or JSON (by extension) with a `version` field; older versions are migrated in memory (`scenestore.SceneMigrations` / `RoomMigrations`), see [scene-files.md](../configuration/scene-files.md). `ConfigStore` reads scene and room files on demand (`ListSceneConfigs` scans the folder, `GetSceneConfig` reads one file, so activating or resetting a scene uses the file as it is now; `CurrentRoom` checks the room file on every call and parses it again when its name, size or modification time changed); nothing is watched and the active scene is not re-instructed when its file changes. An invalid file is skipped and listed by `ConfigStore.Errors` (returned in `scenes/v1.ListScenesResponse.config_errors`). Rows contain JSON. Scene and room IDs are file names, so `ConfigStore` only accepts `[A-Za-z0-9_-]` IDs, besides the `<pack>:<scene>` ID of a [content pack](#content-packs) scene, whose two parts follow the same rule. It checks that a file's `id`, when given, matches its file name.

### Content packs

A [content pack](../configuration/content-packs.md) is a folder `packs/<pack id>/` with its own `scenes/` and `shared/`. Its scenes have the ID `<pack id>:<scene id>` (`scenes.JoinID` / `SplitID`), which their saved state is keyed by (within a campaign, like any scene) and what the API and drivers see. It is never used as a file name: `ConfigStore` and `infrastructure/assets` split it and map it to the pack's folder. A pack is third party content, so links inside it are not followed, its scenes have no campaign, and its references can't leave the folder they start in. `shared:/` in a pack's files means the pack's shared folder, falling back to the GM's.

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

**Info boards** show the [journal](../journal.md) of the [campaign being played](#campaigns-and-sessions): the titles of the entries that are not hidden, and one handout (title, text, image), never notes. The handout is the entry the instruction names with `Handout`, or the one the GM picked during play (`State.Handout`, dropped on a variant switch). `SceneService` reads the journal through the `JournalReader` port and fills `ScreenInstruction.InfoBoard`, derived and never stored like a battle map's `Entities`. `JournalService` tells it about changed entries, and `CampaignService` about a deleted campaign (`JournalListener`), which re-instructs only the info boards. When the journal can't be read the boards are emptied, as what they showed may have been hidden since. Nothing scrolls: text that doesn't fit the screen is cut off.

#### Overlays

Any view can carry `Overlays`: widgets drawn on top of it. This lets a scenery screen also show the initiative tracker, or portraits of the entities in the scene, without needing a dedicated view per combination.

| Overlay      | Purpose                                                        |
| ------------ | -------------------------------------------------------------- |
| `initiative` | Initiative / turn order tracker                                |
| `entities`   | Names / portraits of the scene's visible (non-hidden) entities |
| `custom`     | Client component chosen by `Component`, configured by `Params` |

Overlays are part of the screen instruction, so a variant (e.g. `combat`) can add the initiative tracker to the wall screen by overriding that target's instruction, and only that screen is re-instructed.

The `engine/screens` package (`ScreenHandler`, `ScreenManager`, `state.ScreenState`) is the transport for the `screen` integration: the screen driver (`infrastructure/outputs/screen`) translates a `ScreenInstruction` into `ScreenState` and broadcasts it to the screen's listeners. There is one `ScreenHandler` per screen device, so the WebSocket `screenId` is the device ID and routing by role or device is answered by the room's bindings.

### Lights

`LightInstruction`: `On`, `Color` (hex), `Brightness` (0–1), `Effect` (integration specific, e.g. `candle`), `Fade`. Planned integrations: Philips Hue, Matter, Home Assistant, custom.

### Music

`MusicInstruction`: `Action` (`play`/`pause`/`stop`), `Source` (integration specific URI, e.g. `spotify:playlist:...`), `Volume` (0–1), `Shuffle`, `Loop`, `CrossFade`. Planned integrations: Spotify, iTunes / Apple Music, custom.

### Custom devices

`CustomInstruction`: an opaque JSON `Payload` per target, passed through untouched. Intended for MQTT first (fog machines, rumble packs, Arduino props), but any event bus can implement a driver.

The MQTT driver (`infrastructure/outputs/mqtt`, set up in [configuration/integrations.md](../configuration/integrations.md)) publishes each custom instruction, retained, to the device's topic (default `mechanus/devices/<device-id>/set`), announces scene changes on `mechanus/events/scene` and its availability on `mechanus/status`. Topics, payloads and reconnect behaviour are in [communication/mqtt.md](./communication/mqtt.md). The retained message of a released target stays on the broker until `Transition.Released` is handled.

## Code map

```ascii
server/
├── engine/
│   ├── devices/            Device, Kind, Room (target → device bindings), integration identifiers   [config]
│   ├── scenes/
│   │   ├── config.go       Config, Entity, Variant                                                    [config]
│   │   ├── battlemap.go    BattleMap: grid + ordered image / entity layers, parsing, validation       [config]
│   │   ├── adjust.go       Adjustment (live changes), Preset, Targets                                   [both]
│   │   ├── state.go        State, EntityState (hidden / removed / position), Camera                  [state]
│   │   ├── scene.go        Scene = Config + State, Load                                               [both]
│   │   ├── session.go      Session: the scene a campaign is playing                                  [state]
│   │   ├── instructions.go Instructions and the per-kind instruction types
│   │   └── transition.go   Ref, Transition, NewTransition
│   └── screens/            Screen WebSocket fan-out — the transport for the "screen" integration; play.go: SceneController port for token / camera moves
├── application/
│   ├── scene_service.go    SceneService + ports: SceneConfigStore, RoomConfigStore, SceneStateStore, OutputDriver, SceneListener, JournalReader
│   ├── scene_session.go    Campaign switching and restoring the active scene on startup + port: SessionStore
│   └── device_monitor.go   DeviceMonitor (status per device, instruction timeout) + port: DeviceChecker
└── infrastructure/
    ├── assets/             Resolves scene / shared asset references to hashed URLs, serves /assets/, manages the files
    ├── outputs/            Settings shared by all integrations
    ├── outputs/screen/     Screen driver: ScreenInstruction → ScreenState on the device's screen, live token / camera moves; Controller for screen play actions
    ├── outputs/mqtt/       MQTT driver: CustomInstruction → retained envelope on the device's topic
    ├── scenestore/         ConfigStore (file storage), StateStore (database)
    └── storage/            Generic file / database storage providers
```

## Status

**Implemented**: the domain model above with the config / state split, variant resolution, live overrides, info boards showing the campaign journal with a handout the GM picks (`SetHandout`, from the journal page), entity status tracking, transition change detection, `SceneService` with load / exit persistence, `scenestore` adapters for file storage and the database, and tests for each. `SceneService` is wired in `components` with the instance's single room (`rooms/room.yaml`, `scenestore.RoomID`; a missing room file is an empty room) saves the active scene on `BeforeShutdown` and restores it on startup. Scene state is kept per campaign, with one [session](#campaigns-and-sessions) each. Paired devices (`application.DeviceService`) are registered in the database and can be bound to a target, those bindings are merged into the room when it is read. Battle map format v0 (`scenes.BattleMap`, [battle-maps.md](../configuration/battle-maps.md)) with an example scene in `docs/examples/battlemap`. The screen driver (`infrastructure/outputs/screen`) turns a `ScreenInstruction` into screen state (view, asset URL, and for battle maps the grid settings, layers, visible entities and instance groups) and pushes it to the device's screen; screens are keyed by device ID. The client draws it with the layer system in `client/src/lib/2d/layers`. `scenes/v1.SceneService` (ConnectRPC) lists scenes, activates them, switches variant, returns the active scene with its entities, and reveals / hides / spawns / removes / moves entities resets a scene to its config, and adjusts lights, music and custom presets live (`Adjust`, `ClearAdjustment`); the GM view (`/views/game-master/`) has the light, music and preset controls, the entity controls and a reset button per scene. Fog of war over battle maps, revealed by the GM from the screen, is kept in the scene state and filtered per connection. Token positions and a camera per target are kept in the scene state, and screens send token moves, pans and zooms over the screen WebSocket ([communication.md](./communication/websocket.md#supported-client-messages)), which are validated and sent to the screens of the scene without reloading the map. Scene and shared assets are served under `/assets/` with a content hash (`infrastructure/assets`), and the images and videos among them can be uploaded, listed, renamed and deleted (`assets/v1.AssetService` and an HTTP upload, see [communication.md](./communication/assets.md)) in the asset browser (`/views/game-master/assets/`). [Content packs](#content-packs) add scenes and shared assets from drop-in folders, marked with the pack in the GM view and the asset browser; and shared [tokens](#tokens). Characters can be placed on the map (`SceneService.PlaceCharacter`), players upload images for and edit their character's token on the campaign page, and GMs edit shared tokens (`tokens/v1.TokenService`, `/views/game-master/tokens/`). The [driver framework](#driver-framework) is in place with integration config sets and `DeviceMonitor` (device statuses in the GM view), and the MQTT driver (`infrastructure/outputs/mqtt`) delivers custom instructions, scene events and availability.

**Not implemented yet**:

- Battle map play: walls and other layer kinds ([M3](../openspec/README.md#m3--live-play-on-the-battle-map)). Only a GM can use the scene API; other users move only the tokens they control; paired devices can only pan and zoom. A spawned entity without a position isn't drawn until it is moved.
- The `initiative` and `custom` overlays, and the `entities` overlay on views other than the battle map.
- Authoring: no tooling or API to create / edit scene and room configs (files have to be written by hand). Their images and videos can be managed in the app, and `mechanus maps import` adds battle maps from Universal VTT files and from Dungeondraft's own map files, the latter drawn with textures that `mechanus maps import-assets` copies from an installed Dungeondraft.
- Saving scene state during play, not only when a scene is loaded or exited ([`save-state-during-play`](../openspec/changes/save-state-during-play/)).
- No drivers other than the screen and MQTT drivers: Hue, Matter, Home Assistant, Spotify, iTunes.
- Device statuses are polled by the GM view, not pushed when a device drops out.
- Handling of `Transition.Released`.

## Extending

**Adding something to a scene**: first decide whether it is configuration (prepared before play, read from files) or state (changes during play, saved to the database). Configuration goes on `Config` / `Variant`; state goes on `State`, storing only the difference from the config. Never mutate a `Config` at runtime.

**Adding an integration driver**

1. Implement `application.OutputDriver` in `server/infrastructure/outputs/<integration>/` (type-switch on the `scenes.Instruction`; ignore kinds you do not handle). See [Driver framework](#driver-framework) for the optional parts, `infrastructure/outputs/mqtt` is the example.
2. Read device specific settings from `Device.Config` (light ID, entity ID, MQTT topic, ...). Global settings (credentials, bridge / broker address) go in a Viper config set named `integrations.<integration>`, registered in `cmd/server.go`.
3. Add an identifier constant in `engine/devices/kind.go` if it is new.
4. Register the driver in `createSceneService` in `components/outputs.go`, wrapped by `DeviceMonitor.Track`.
5. Document the settings in `docs/configuration/integrations.md` and run `just server documentation`.

**Adding a view kind**: add a `ViewKind` constant in `engine/scenes/instructions.go`, then teach the screen driver and the client renderer about it. Prefer `ViewCustom` + `Component` for one-off views.

**Adding a device kind**: add a `devices.Kind`, an instruction type implementing `scenes.Instruction`, a map on `Instructions`, and extend `Merge`, `Changes`, `Released`, `IsEmpty`, and `All`.

## Open questions

- Should variants be able to add / remove / reveal entities (an ambush at night), or only change outputs?
- Should transitions between specific variants be restricted or have their own timing, or is per-instruction fade enough?
- Player views: does a player's personal screen get a target per player, or a role-based view derived from the battle map?
- Should old states be kept per session? (A scene's state can be reset to its config with `Reset`; only the latest state per campaign is kept.)
