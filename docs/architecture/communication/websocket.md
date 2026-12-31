# Screen WebSocket protocol

Used for the continuous bidirectional screen state stream. Each screen view (GM, player, device/TV) maintains a WebSocket connection and receives server-pushed state updates.

## Connection URL

```text
<ws|wss>://<host>[:<port>]/api/v1/screen/{screenId}/{connectionId}
```

**screenId** — the screen to show, which is the **device ID** of a screen device: there is one screen per screen device, and `ScreenManager.GetOrCreate` creates it on the first connection (or the first scene instruction) for that ID. What it shows is decided by the active scene through the room's target bindings — see [scenes.md](../scenes.md#screens--views). The device view (`/views/devices/`) uses its persisted device ID (`localStorage` `device-id`). `?device=<id>` looks at the screen of another device instead, which takes a logged in user: a device token is only good for the device's own screen.

**connectionId** — the connecting user ID or device ID.

## Authentication

Authentication is optional when connecting and enforced per route: the handler resolves the connection to a user, a paired device or an anonymous device, and the route's policy (`anonymous`, `device`, `user`, `role:<role>`) decides whether it may proceed. An invalid credential is rejected rather than treated as anonymous. See [authentication.md](../authentication.md#device-authentication) for the policies and the device pairing flow.

| Client type      | Credential                                                           |
| ---------------- | -------------------------------------------------------------------- |
| Player / GM      | User JWT, `Authorization: Bearer <token>` (browsers: see below)      |
| Paired device    | Device token from pairing, `Authorization: Device <token>` (browsers: see below) |
| Anonymous device | None; only allowed on `anonymous` routes such as pairing             |

The screen WebSocket has the `device` policy: paired devices and users. A connection without a credential gets a `401`.

## Connection headers

Browsers cannot set headers on `new WebSocket(...)`, so every header that a browser client needs also has a query parameter fallback; the header wins when both are present.

| Header            | Query fallback | Description                                                                                |
| ----------------- | -------------- | ------------------------------------------------------------------------------------------ |
| `Authorization`   | see below      | `Bearer <jwt>` (user) or `Device <token>` (paired device); any other scheme is rejected    |
| `X-Device-ID`     | `deviceId`     | Stable device ID, stored in `screens.ConnectionInfo.DeviceID` and on the connection's logger |
| `X-Device-Type`   | `deviceType`   | Hardware (`screen`, `table`, `tablet`, `phone`, `desktop`, `other`; unknown → `other`), stored in `ConnectionInfo.Hardware`. Metadata only |
| `X-Connection-ID` | —              | Planned: a UUID for tracking/telemetry per connection — not yet read by the handler        |

### Browser credentials

A browser can't send `Authorization`, so a user JWT is also read from two browser-friendly places. `authentication.BearerFromHeaders` checks, in order:

1. `Authorization: Bearer <jwt>`
2. A `Sec-WebSocket-Protocol` entry `mechanus.bearer.<jwt>`. The client's `WebsocketHandler` opens the socket with `new WebSocket(url, ["mechanus.v1", "mechanus.bearer.<jwt>"])`; the server always selects `mechanus.v1`, so the token is never echoed back.
3. The `access-token` cookie, holding the URL-encoded `Bearer <jwt>` the client stores after login. Browsers send it on the upgrade request automatically.

A paired device in a browser passes its device token as a `Sec-WebSocket-Protocol` entry `mechanus.device.<jwt>`, in the same way. A device token is looked for first (`authentication.DeviceTokenFromHeaders`), so a browser that is a paired device stays that device when a user logs in on it.

A query parameter is deliberately not supported: URLs end up in logs and history. Cookie-based auth is safe from cross-site WebSocket hijacking only because `coder/websocket` rejects an `Origin` that doesn't match the `Host` by default — keep that check if `acceptOptions` ever sets `OriginPatterns`.

The route policy runs before anything else and the handler only creates the screen once the WebSocket is accepted, so failed or unauthenticated requests leave nothing behind.

## Message framing

Messages are proto3-encoded (`screens/v1`). The server sends `ServerMessages` (a batch of `ServerMessage`); the client sends `ClientMessages` (a batch of `ClientMessage`).

Request/response correlation: if a `ClientMessage` carries a non-empty `id` field, the server echoes it in all `ServerMessage` responses for that request.

## Supported client messages

| Message type          | Description                                                |
| --------------------- | ---------------------------------------------------------- |
| `Ping`                | Ping a spot of the battle map (grid units). Logged in users and paired touch screens |
| `Measure`             | A ruler shown to others, sent while held and with `done` when let go |
| `InitialSetupRequest` | Sent on connect; server responds with initial screen state, plus the splash screen while the screen has not been instructed (view `blank`) |
| `MoveEntity`          | Move a token on the battle map the screen shows (entity ID, top left corner in grid units). Logged in users who control the entity, and GMs |
| `SetCamera`           | Pan / zoom the battle map the screen shows (center in grid units, zoom between 0.1 and 10). GMs and the screen's own device |
| `ChangeFog`           | GMs only: switch the fog of war on or off, reveal or fog a polygon, or cover everything again |

Play actions (`MoveEntity`, `SetCamera`, ...) are handed by the `screens.MessageHandler` to its `SceneController` (`infrastructure/transport/screens.Controller`), which checks the role of the connection and applies them to the active scene through `SceneService`, see [the path of a play action](../server.md#the-path-of-a-play-action). They need the screen to show a battle map of the active scene. GMs may move every token; other users only the tokens in whose `controlled_by` they are, and none while the GM has locked movement (`SceneService.SetEntityControllers` / `SetMovementLock`). A refused action is answered with an `ActionError` carrying the request's `id`; the connection stays open. A move is sent to every screen showing a battle map of the scene as an `EntityUpdate`, a camera change as a `camera_update` to every screen bound to the same target; both are kept in the scene's state, see [scenes.md](../scenes.md#entities). A paired device follows the `touch` setting of the room ([scene-files.md](../../configuration/scene-files.md#touch-screens)): it may pan and zoom unless it is `none`, and move tokens only with `control`, as the configured user or as a GM. The GM can lock the touch screens (`SceneService.SetTouchLock`), which refuses every action of a paired device. `ScreenState.touch` tells the screen what is allowed, so it doesn't show moves that would be refused. The device view (`/views/devices/`) lets whoever may drag tokens (snapped to the grid), drag the map to pan and use the wheel or two fingers to zoom. A paired device sends its camera; a logged in user's pan and zoom stay in their own browser (ignoring `camera_update` until **Follow table** or another map), unless a GM turns on **Move the table**.

`Ping` and `Measure` go to every screen showing the same battle map file as the sender's (`SceneService.Ping` / `Measure`), and are not stored. The server sets the name. `ScreenState.ruler` says how the campaign counts distance.

## Server messages

| Message                                | Description                                                                                |
| -------------------------------------- | ------------------------------------------------------------------------------------------ |
| `InitialSetupResponse`                 | Answer to `InitialSetupRequest`, carries the screen's current `ScreenState`                |
| `ScreenState`                          | Full snapshot; the client replaces everything it renders. Sent by `ScreenHandler.SetState` |
| `EntityUpdate`                         | Add or replace one entity in a layer (token moved, revealed, spawned)                      |
| `EntityRemove`                         | Remove one entity from a layer                                                             |
| `Camera` (`camera_update`)             | Change the visible part of the view (pan / zoom)                                           |
| `SplashScreen`                         | Show / hide the title card                                                                 |
| `SceneChange` / `SceneChangeCompleted` | Scene load started / finished                                                              |
| `Ping`                                 | A ping on the battle map, with the sender's name                                           |
| `Measure` (`measure_update`)           | Somebody's ruler; dropped by the screen when it stops being sent                           |
| `ActionError`                          | A play action of this client was refused (code + reason)                                   |

`ScreenState` (`screens/v1/state.proto`) is what the Pixi.js renderer draws:

| Field           | Content                                                                                                                                                   |
| --------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `view`          | `ViewKind` (battlemap, scenery, infoboard, custom, splash, blank), its `Asset`, `component`, `params` and `overlay`s — mirrors `scenes.ScreenInstruction` |
| `layer`         | Ordered layers (bottom first), by `LayerKind`. Image: asset, position, size, opacity. Entities: `Entity` (id, name, `EntityKind`, asset, position / size in grid units, rotation, hidden) and `InstanceGroup` (one asset at many positions) |
| `grid`          | Offset, cell size (in pixels of the view's asset), whether lines are shown and their colour                                                               |
| `camera`        | Center (grid units) and zoom                                                                                                                              |
| `map_id`        | Which battle map is shown, the same while it is only drawn again                                                                                          |
| `environment`   | In-game time, background colour, light intensity                                                                                                          |
| `splash_screen` | Optional title card                                                                                                                                       |

The server-side model is `infrastructure/transport/screens/state`; `ScreenState.ToProto()` converts it. `EntityUpdate` and `camera_update` are sent for token and camera moves (`ScreenHandler.MoveEntity` / `SetCamera`, which also update the screen's state so a later connection gets them); Reveal / hide / remove of an entity re-send the battle map. Walls are not in the model yet.

A screen has one state but not every connection gets the same of it: while fog of war is on, only GM connections get fogged tokens and the map's rooms (`ToProto` / `GMProto`). A fog change is sent as a `fog_update`, with `EntityUpdate` / `EntityRemove` for the tokens it uncovers or hides from the others; `EntityRemove` is also sent when a token moves into the fog.

## Server-side flow

`infrastructure/transport/http.WebsocketSplitter` intercepts HTTP requests with `Upgrade: websocket` before they reach the ConnectRPC router, handing them to `infrastructure/transport/websocket.WebsocketHandler`.

The handler first resolves the connection's identity and checks it against its policy, then checks the device ID against a device token, resolves the screen ID (the device ID), and registers the connection with `infrastructure/transport/screens`: the `ScreenHandler` for that screen ID manages the listener set and broadcasts state to all connected clients for that screen, and the `MessageHandler` handles what the connection sends.

Every connection gets its messages in the order they were produced. `Broadcast` and `ScreenConn.Send` only queue a message, which a single writer per connection then writes, so a slow client never holds up the sender. The `ScreenHandler` queues state changes under the same lock that guards the state, including the `InitialSetupResponse`, so an older state can't overtake a newer one. A connection that has 256 messages waiting is closed with `1013` (try again later), and one whose write fails or takes longer than 10 seconds is dropped; the client reconnects and gets the current state with its initial setup.

