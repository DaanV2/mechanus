# Scene service and drivers

How the server implements [scenes and outputs](./scenes.md): the service that owns the active scene, the framework integrations plug into, where everything is stored, and how to extend it. Read the concepts page first.

## SceneService

Four types in `server/application/services/scenes` share the work:

| Type           | Does |
| -------------- | --- |
| `SceneService` | Keeps the active scene and its state, and what the devices were last told |
| `SessionHandler` | Keeps which campaign is being played, saves that and the scene each campaign is playing, and tells the `SessionEvents` of the event bus. Only `SceneService` changes it, under its own lock, as the campaign changes together with the scene |
| `Composer`     | Builds the instructions of a scene from the journal, distance settings and characters |
| `Dispatcher`   | Brings instructions and live battle map changes to the devices of the room, through their drivers |

They reach the rest of the server through ports:

| Port               | Backed by    | Used for                                          |
| ------------------ | ------------ | ------------------------------------------------- |
| `SceneConfigStore` | file storage | `GetSceneConfig(sceneID)`                         |
| `RoomConfigStore`  | file storage, plus the bindings of paired devices (`devices.Service.Room`) | `CurrentRoom()` — devices and target bindings     |
| `SceneStateStore`  | database     | `LoadSceneState` / `SaveSceneState` per campaign and scene |
| `SessionStore`     | database     | The current campaign, and `LoadSession` / `SaveSession` per campaign. Used by the `SessionHandler` |
| `OutputDriver`     | integrations | `Apply(scene, target, device, instruction)`, one per integration |
| `BattleMapReader`  | file storage | `LoadBattleMap(sceneID, ref)`: the battle map files scenes refer to (`assets.Store`) |
| `BattleMapDriver`  | integrations | Live battle map changes: moved tokens, camera, fog, pings and rulers (optional) |
| `journals.Reader`, `RulerReader`, `CharacterLookReader` | journal, campaign and character services | What info boards show, how distance is measured, the tokens of characters. Read by the `Composer` |

| Method                         | Effect                                                                  |
| ------------------------------ | ----------------------------------------------------------------------- |
| `SwitchCampaign(campaignID)`   | Save and leave the active scene, resume the campaign's scene (see [Campaigns and sessions](./scenes.md#campaigns-and-sessions)). |
| `Activate(sceneID, variantID)` | Load (see [Lifecycle](./scenes.md#lifecycle)). Same scene → only switches variant. |
| `SetVariant(variantID)`        | Switch variant of the active scene, clears live overrides.              |
| `Adjust(overrides)`            | Apply whole instructions as live overrides to the active scene.                               |
| `ApplyAdjustment(adjustment)` | Change one target of the active scene, keeping the rest of its instruction. |
| `ClearAdjustment(kind, target)` | Drop one target's live override. |
| `Exit()`                       | Save state, deactivate. Intended for `BeforeShutdown`.                  |
| `Active()`                     | Active scene + variant.                                                 |
| `SetEntityHidden` / `SpawnEntity` / `RemoveEntity` | GM entity controls on the active scene; a transition, so only battle map screens are re-instructed and hidden entities are never sent. |
| `SetEntityCharacter(entityID, characterID, ownerID)` | Link an entity to a character, or unlink it, kept in the state. The character's player gets control of the entity. |
| `PlaceCharacter(characterID, ownerID, name, position)` | Put a character on the map, see [tokens](scenes.md#tokens). |
| `SetEntityControllers` / `SetMovementLock` | Who besides the GM may move an entity, and freezing all player movement. `MoveControlledEntity` enforces both for players. |
| `Ping` / `Measure`                          | Shows a ping or ruler on every screen showing the same battle map. Nothing is stored.                              |
| `SetTouchLock`                              | Makes paired devices ignore their touch screens. Part of every screen instruction, so screens learn of it.          |
| `SetLayerGroup(group, visible)` | Show or hide a group of battle map layers (`State.LayerGroups`, handed to the screen as `ScreenInstruction.LayerGroups`). |
| `MoveEntity(entityID, position)` / `MoveEntityOn(deviceID, ...)` | Store the position; screens showing a battle map get just the token through the `BattleMapDriver`. The first move of an entity re-instructs them instead, as the map may not draw it yet. Hidden entities are moved silently. A move made on a screen (`MoveEntityOn`, `MoveControlledEntity`, `MoveEntityByTouch`) is refused when that shows no battle map, as are fog and camera changes. |
| `SetCamera(deviceID, camera)`  | Set the camera of the battle map targets the device shows; every device bound to those targets follows through the `BattleMapDriver`. |
| `MoveEntityByTouch`, `SetCameraByTouch`, `PingByTouch`, `MeasureByTouch` | The same actions on the touch screen of a paired device: the touch setting of the room, the touch lock and whom the device acts as are checked under the lock of the action. |
| `SetFogEnabled` / `AddFogShape` / `ResetFog` | Fog of war (`State.Fog`, handed to the screen as `ScreenInstruction.Fog`): polygons applied in order, shared by all variants. Sent through the `BattleMapDriver`, so the map isn't reloaded. The screen filters fogged tokens per connection, see [websocket.md](communication/websocket.md). |
| `Snapshot()`                   | What is being played, all of the same moment: the campaign, and the active scene with its variant, the entities present (hidden ones included), what can be adjusted, info boards, locks and layer groups. Which layer groups there are comes from the map file, read through the `BattleMapReader` after the lock is released. |
| `Reset(sceneID)`               | Replace a scene's state with a fresh one from its config and save it. The active scene is reset in place and every device re-instructed, like a fresh activation; another scene picks it up on its next activation. |

The `Composer` builds the instructions of a scene: `Scene.Instructions()`, filled in with the journal, ruler and character tokens as they are at that moment. It keeps no copies, reads only what a screen shows, and leaves out what can't be read. When such data changes, an event of the service that owns it (see [server.md](./server.md#how-services-work-together)) runs `Refresh`, which composes again and sends what differs.

What differs is found by comparing with `sent`: what the devices were last told. Live changes (tokens, cameras, fog) are copied into it, so the next change doesn't send the map again.

Token and camera moves skip the full transition: an optional `BattleMapDriver` per integration (given to `NewDispatcher`, the screen driver for `screen`) applies them to a device in place, so dragging a token doesn't reload the map. The `Change` they return has no transition.

Each change computes a transition and dispatches `Changes`: for every changed instruction, find the devices bound to its target with the matching kind and hand each to the driver registered for `device.Integration`. The errors of devices (including `ErrNoDriver`) are returned in `Change.DeviceErrors`; the scene is active regardless.

### Order and waiting

Every device has a queue in the `Dispatcher`, shared by instructions and live changes. A device gets its work one by one, in the order the changes were made, and a slow or unreachable device only holds up itself.

While holding its lock, `SceneService`:

1. Does everything that can fail: reads and validates, composes the next scene and reads the room (`stage`), and saves. The session or current campaign is saved last, as that decides what is resumed after a restart. When any of this fails the change is refused, and the scene, what is resumed and what the devices show stay as they were.
2. Makes the change in memory, updates `sent` and adds the work to the queues (`swap`). This can't fail, and gives the order.

A change within the scene mutates its state in place, so it reads the room first and composes after the mutation. The room isn't read when it is known beforehand that no device has to be told: one that can't be read doesn't keep the GM from switching to a campaign without a scene, or from moving a hidden entity.

Then it:

3. Releases the lock, and raises `AfterLiveChange` when the scene changed, also when no device has to be told. It doesn't wait for the devices first: a slow light must not hold up the [pages that follow the scene](./communication/updates.md). A refused change, a ping, a ruler and a refresh that changes nothing raise none. When another campaign is being played, `AfterSwitch` is raised just before.
4. Waits for the devices of this change only, to return their errors. The change was made, also when a device fails. Other changes go on meanwhile.
5. When the scene or variant changed, raises `AfterSceneChange`, in the order of the changes. If an earlier change still waits for its devices, its caller raises that of the later one as well. Who listens must not change the scene.

Queued work doesn't stop when the request is cancelled: `sent` already counts it as done. The time limit per instruction still applies. On shutdown the scene is saved first, and then `BeforeShutdown` waits for the queues to empty, until its deadline.

Every method that changes something returns a `Change`: the transition, whether the scene changed (also when no device had to be told, as for a hidden entity), and the errors of devices. An `error` next to it only means that nothing was changed.

In code: a method that changes the scene goes through `update` or `tell` (`pending.go`), which take the lock, release it, and then wait. Nothing called while holding the lock may wait for a device, and nothing that can fail comes after the change.

#### From a change to the devices, pages and brokers

<!-- go-document-it: generated from server/application/services/scenes/pending.go (SceneService.await); edit the Go comment instead of this section -->

await tells that the scene changed, waits for the devices of the change, and returns it with the errors of those that
failed. The caller doesn't hold the lock.

	GM or player ──► SceneService
	                   │
	                   │ with the lock: validate, save, change the scene
	                   ├──► Dispatcher: queue the work per device ──► devices
	                   │
	                   │ without the lock
	                   ├──► Sessions.AfterSwitch         when another campaign is being played
	                   ├──► Scenes.AfterLiveChange ────► pages, and the [Autosaver]
	                   │
	                   │ wait for the devices of this change
	                   ├──► Scenes.AfterSceneChange ───► MQTT broker, when the scene or variant changed
	                   ▼
	                 Change: the transition and the errors of devices

## Driver framework

Everything an integration needs is the same for screens, lights, music and custom devices:

| Need                        | How                                                                                                                                                  | Code                                        |
| --------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------- |
| Deliver an instruction      | `OutputDriver.Apply`: type-switch on the instruction, must be safe for concurrent use and return when `ctx` is done                                   | `services/scenes.OutputDriver`              |
| Per-device settings         | `Device.Config` from the room file (light ID, entity ID, topic, speaker, ...)                                                                        | `devices.Device`                            |
| Global settings and secrets | A Viper config set `integrations.<integration>` next to the driver, an empty address / credential disables the integration. Hue and MQTT can also be [set up while running](#integrations-set-up-while-running) | `infrastructure/outputs/<integration>`      |
| A shared connection         | Optional `lifecycle` hooks on the driver: connect in `AfterInitialize` without waiting for it, close in `AfterShutDown`                              | `infrastructure/lifecycle`                  |
| Health per device           | `devices.Monitor.Track` records the outcome of every instruction. A driver that knows better implements `devices.Checker`, whose answer is authoritative | `services/devices.Monitor`, `devices.Status` |
| A time limit                | `devices.Monitor.Track` gives every instruction at most `integrations.apply-timeout`                                                                   | `services/devices.Monitor`                 |
| Reacting to scene changes   | A function registered with `Scenes.AfterSceneChange` of the event bus, in `createDispatcher` | `components/outputs.go`                     |

`devices.Monitor.Statuses` returns `unknown`, `online` or `offline` with a reason for every device in the room. A device whose integration is not configured is `offline` with `ErrNoDriver`. Status is runtime information and is not stored. Each status also carries the device's name, kind and the targets it is bound to. The screen driver checks a screen device by its connection: `online` while the device itself has its screen open (a user looking at the same screen doesn't count), otherwise `offline` with `screen.ErrNotConnected`. The GM reads the statuses through `SceneService.ListDeviceStatuses` (`scenes/v1`), shown in the GM view's Devices table, refreshed after every action of that GM and every 10 seconds.

### Integrations set up while running

Hue and MQTT can change while the server runs. `integrations.Service` (`application/services/integrations`) owns their settings: from the server configuration, else from secret storage. `connections.Manager` (`infrastructure/outputs/connections`) has one driver per integration registered in the dispatcher for as long as the server runs, which forwards to the connection of the current settings. Without settings it answers like a missing driver (`ErrNoDriver`).

Replacing a connection closes the old one before it starts the new one, as two MQTT connections with one client ID push each other off. Instructions sent in between fail, and an MQTT instruction that had not reached the old broker is not carried over.

### Light providers

Light integrations don't implement `OutputDriver` themselves. They implement `lights.Provider` (`application/services/lights`), and share one driver:

| Piece             | What it does |
| ----------------- | --- |
| `Provider`        | `Lights` lists every light with its capabilities and whether it can be reached; `Set` carries out an `Action` on one. Connecting and settings are the usual lifecycle hooks and config set |
| `lights.Fit` (`engine/lights`) | Turns a `LightInstruction` into an `Action` that holds only what the light supports, and says what was left out |
| `lights.Driver`   | Finds the light in the device's `light` setting, fits the instruction to it, and checks its status |

Capabilities are `brightness`, `color`, `color_temperature`, `fade` and `effects` (with their names); every light can turn on and off. A light with colour temperature but no colour gets the white closest to the colour, 2000 to 6500 K. A nil field of an `Action` leaves the light as it is, an empty `Effect` stops a running effect.

A provider clamps `Temperature` to the range of the light itself, as `Fit` only keeps it between 2000 and 6500 K. It answers `Lights` from memory and refreshes it itself, as it is called for every instruction and status read, and the driver keeps no copy. It gives each call to a device its own span, keeps within the rate limits of its system and converts colours to its own colour space. `infrastructure/outputs/virtual` is the example.

How the integrations fit, of these only Philips Hue is built (`infrastructure/outputs/hue`):

| Integration    | Instruction        | `Device.Config`    | Config set                 | Status                         |
| -------------- | ------------------ | ------------------ | -------------------------- | ------------------------------ |
| Philips Hue    | `LightInstruction` | `light`: light, room, zone or entertainment area ID | `integrations.hue` | bridge up, light reachable |
| Home Assistant | `LightInstruction` | `light`: entity ID | `integrations.homeassistant` | connected, entity available  |
| Spotify        | `MusicInstruction` | speaker ID         | `integrations.spotify`     | token valid, speaker available |

Not covered by the framework: the Spotify OAuth flow on a LAN-only server is still an open question (see [`add-spotify-music-driver`](../openspec/changes/add-spotify-music-driver/design.md)), and Matter commissioning would need its own setup flow.

## Storage layout

`infrastructure/persistence/stores/scenestore` reads configuration with `infrastructure/config/configfile` and keeps state with the generic `infrastructure/persistence/stores/keyvalue` providers:

| Data          | Provider                                     | Location                                  |
| ------------- | -------------------------------------------- | ----------------------------------------- |
| Scene configs | `scenestore.ConfigStore` (YAML / JSON)       | `<app config dir>/scenes/<scene id>.yaml`, or `packs/<pack id>/scenes/<scene id>.yaml` |
| Shared tokens | `scenestore.ConfigStore` (YAML / JSON)       | `<app config dir>/tokens/**/<token id>.yaml`, or `packs/<pack id>/tokens/**` |
| Rooms         | `scenestore.ConfigStore` (YAML / JSON)       | `<app config dir>/rooms/<room id>.yaml`   |
| Battle maps   | `assets.Store.Open`, read by the screen driver | `<app config dir>/scenes/<scene id>/.../*.map.json` |
| Scene states  | `NamedDBStorage(db, "scene")`                | `key_values` row `state/scene/<campaign id>/<scene id>` |
| Sessions      | `NamedDBStorage(db, "session")`              | `key_values` row `state/session/<campaign id>` |
| Current campaign | `NamedDBStorage(db, "campaign")`          | `key_values` row `state/campaign/current` |
| Audit logs    | `persistence/stores/auditlog`, written by `services/audit` | `<app user data dir>/campaigns/<campaign id>/logs/<start time>.log`, see [audit logs](../configuration/config-file.md#audit-logs) |

Config files are YAML or JSON (by extension) with a `version` field; older versions are migrated in memory (`scenestore.SceneMigrations` / `RoomMigrations`), see [scene-files.md](../configuration/scene-files.md). `ConfigStore` reads scene and room files on demand (`ListSceneConfigs` scans the folder, `GetSceneConfig` reads one file, so activating or resetting a scene uses the file as it is now; `CurrentRoom` checks the room file on every call and parses it again when its name, size or modification time changed); nothing is watched and the active scene is not re-instructed when its file changes. An invalid file is skipped and listed by `ConfigStore.Errors` (returned in `scenes/v1.ListScenesResponse.config_errors`). Rows contain JSON. Scene and room IDs are file names, so `ConfigStore` only accepts `[A-Za-z0-9_-]` IDs, besides the `<pack>:<scene>` ID of a [content pack](#content-packs) scene, whose two parts follow the same rule. It checks that a file's `id`, when given, matches its file name.

### Content packs

A [content pack](../configuration/content-packs.md) is a folder `packs/<pack id>/` with its own `scenes/`, `shared/` and `tokens/`. Its scenes have the ID `<pack id>:<scene id>` (`resources.JoinID` / `SplitID`), which their saved state is keyed by (within a campaign, like any scene) and what the API and drivers see. It is never used as a file name: `ConfigStore` and `infrastructure/assets` split it and map it to the pack's folder. A pack is third party content, so links inside it are not followed, its scenes have no campaign, and its references can't leave the folder they start in. `shared:/` in a pack's files means the pack's shared folder, falling back to the GM's.

## Code map

```ascii
server/
├── engine/
│   ├── devices/            Device, Kind, Room (target → device bindings), integration identifiers   [config]
│   ├── color/              RGB, CIE xy and white temperatures
│   ├── lights/             Light, capabilities, actions and fitting an instruction to a light
│   ├── resources/          Content pack IDs, references to shared assets                                 [config]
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
│   ├── services/lights/    Light driver and the Provider port
│   ├── services/scenes/
│   │   ├── service.go      SceneService: activating and changing the scene
│   │   ├── interfaces.go   Ports: SceneConfigStore, RoomConfigStore, SceneStateStore, SessionStore, OutputDriver, BattleMapDriver, BattleMapReader
│   │   ├── dispatcher.go   Dispatcher: sending to the devices of the room through their drivers
│   │   ├── delivery.go     The queue per device, and waiting for what was queued
│   │   ├── pending.go      Changing the scene under the lock, waiting for the devices without it
│   │   ├── snapshot.go     Snapshot: what is being played, read in one go
│   │   ├── scene_events.go Raising AfterSceneChange in order
│   │   ├── session.go      Campaign switching and restoring the active scene on startup
│   │   ├── composer.go     Composer: the instructions of a scene with the journal, ruler and tokens + ports: RulerReader, CharacterLookReader
│   │   ├── refresh.go      Refresh, and keeping track of what the devices were told
│   │   ├── infoboard.go    Handouts on the info boards
│   │   ├── tokens.go       Following the tokens of characters
│   │   ├── table.go        Pings and rulers
│   │   ├── touch.go        The play actions of a paired touch screen, and their rules
│   │   ├── fog.go          Fog of war
│   │   └── preview.go      What the targets of a scene would be instructed with, without instructing them
│   ├── services/integrations/ Settings of the integrations set up in the web app + ports: Connections, Bridges
│   ├── services/authoring/  Editing the scene and room files + port: ConfigAuthor
│   ├── services/devices/
│   │   ├── service.go      Pairing devices, and the room with the paired devices bound in it
│   │   └── monitor.go      Monitor (status per device, instruction timeout) + port: Checker
│   └── observability/      Span attributes and device metrics the services share
└── infrastructure/
    ├── assets/             Resolves scene / shared asset references to hashed URLs, serves /assets/, manages the files
    ├── outputs/            Settings shared by all integrations
    ├── outputs/connections/ The connections of Hue and MQTT, replaced when their settings change
    ├── outputs/screen/     Screen driver: ScreenInstruction → ScreenState on the device's screen, live token / camera moves
    ├── transport/screens/  The screen connections, and the play actions they send
    ├── outputs/hue/        Philips Hue: a light provider for one bridge, finding and pairing bridges
    ├── outputs/mqtt/       MQTT driver: CustomInstruction → retained envelope on the device's topic
    ├── outputs/virtual/    Virtual lights: a light provider without hardware
    ├── persistence/stores/scenestore/  ConfigStore (file storage, written only by the editor), StateStore (database)
    └── persistence/stores/keyvalue/    Generic key-value storage in the database
```

## Extending

**Adding something to a scene**: first decide whether it is configuration (prepared before play, read from files) or state (changes during play, saved to the database). Configuration goes on `Config` / `Variant`; state goes on `State`, storing only the difference from the config. Never mutate a `Config` at runtime.

**Adding an integration driver** (for lights, implement a [light provider](#light-providers) and register `applights.NewDriver(provider)`)

1. Implement `OutputDriver` (`application/services/scenes`) in `server/infrastructure/outputs/<integration>/` (type-switch on the `scenes.Instruction`; ignore kinds you do not handle). See [Driver framework](#driver-framework) for the optional parts, `infrastructure/outputs/mqtt` is the example.
2. Read device specific settings from `Device.Config` (light ID, entity ID, MQTT topic, ...). Global settings (credentials, bridge / broker address) go in a Viper config set named `integrations.<integration>`, registered in `cmd/server.go`.
3. Add an identifier constant in `engine/devices/kind.go` if it is new.
4. Register the driver in `createDispatcher` in `components/outputs.go`, wrapped by `devices.Monitor.Track`.
5. Document the settings in a page of its own, `docs/configuration/integrations/<integration>.md`, link it from [configuration/integrations.md](../configuration/integrations.md), add it to `docs/site/src/lib/nav.js` and run `just server documentation`.

**Adding a view kind**: add a `ViewKind` constant in `engine/scenes/instructions.go`, then teach the screen driver and the client renderer about it. Prefer `ViewCustom` + `Component` for one-off views.

**Adding a device kind**: add a `devices.Kind`, an instruction type implementing `scenes.Instruction`, a map on `Instructions`, and extend `Merge`, `Changes`, `Released`, `IsEmpty`, and `All`.
