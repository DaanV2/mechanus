# Communication & Protocols

Mechanus uses three transport mechanisms, all running on the same HTTP/2 listener.

## ConnectRPC (gRPC)

Used for request/response flows: login, user management, campaign CRUD, scene control.

**Proto definitions:** `server/proto/` compiled with [Buf](https://github.com/bufbuild/buf). Generated Go code (server) and TypeScript stubs (client, `src/proto/`) are both produced from the same sources.

Current services:

| Service           | Proto package  | Purpose                                                                     |
| ----------------- | -------------- | --------------------------------------------------------------------------- |
| `LoginService`    | `users/v1`     | Authenticate and issue JWTs                                                 |
| `UserService`     | `users/v1`     | User CRUD, list accounts (GMs get names without roles), admin password reset |
| `CampaignService` | `campaigns/v1` | Create, get, list, update and (soft) delete campaigns, and list / add / remove their players. Members and admins see a campaign; its owner (creator) and admins manage it; players can leave |
| `CharacterService` | `campaigns/v1` | Characters of a campaign: create, list (of one campaign, or all for a GM), rename, delete |
| `SceneService`    | `scenes/v1`    | GM scene control: list scenes, activate a scene, switch variant, get the active scene with its entities, reveal / hide / spawn / remove / move entities, link them to characters, set who controls them, lock player movement, reset a scene to its config, the status of the room's devices (GM) |
| `DeviceService`   | `devices/v1`   | Pair a device (server stream) and refresh its tokens without a login; confirm a pairing, list, revoke and bind devices as an admin |
| `AssetService`    | `assets/v1`    | List, rename and delete scene and shared assets (GM). Uploads are plain HTTP, see [scene assets](#scene-assets) |

ConnectRPC is called from the browser using either the Connect protocol or gRPC-web over HTTP/2. A gRPC reflection endpoint and gRPC health endpoint are available for tooling and infrastructure probes.

**Client:** `client/src/lib/api/client.ts` sets up the transport; service-specific files (`users_v1.ts`, `campaigns_v1.ts`, etc.) wrap the generated stubs.

**Server:** `infrastructure/transport/routers` assembles the route table. gRPC interceptors (logging, auth, telemetry) are wired in `infrastructure/transport/grpc`. Security policies belong in the message handler rather than an interceptor, see [authentication.md](./authentication.md#where-security-checks-go).

## WebSocket — screen protocol

Used for the continuous bidirectional screen state stream. Each screen view (GM, player, device/TV) maintains a WebSocket connection and receives server-pushed state updates.

### Connection URL

```text
<ws|wss>://<host>[:<port>]/api/v1/screen/{screenId}/{connectionId}
```

**screenId** — the screen to show, which is the **device ID** of a screen device: there is one screen per screen device, and `ScreenManager.GetOrCreate` creates it on the first connection (or the first scene instruction) for that ID. What it shows is decided by the active scene through the room's target bindings — see [scenes.md](./scenes.md#screens--views). The device view (`/views/devices/`) uses its persisted device ID (`localStorage` `device-id`). `?device=<id>` looks at the screen of another device instead, which takes a logged in user: a device token is only good for the device's own screen.

**connectionId** — the connecting user ID or device ID.

### Authentication

Authentication is optional when connecting and enforced per route: the handler resolves the connection to a user, a paired device or an anonymous device, and the route's policy (`anonymous`, `device`, `user`, `role:<role>`) decides whether it may proceed. An invalid credential is rejected rather than treated as anonymous. See [authentication.md](./authentication.md#device-authentication) for the policies and the device pairing flow.

| Client type      | Credential                                                           |
| ---------------- | -------------------------------------------------------------------- |
| Player / GM      | User JWT, `Authorization: Bearer <token>` (browsers: see below)      |
| Paired device    | Device token from pairing, `Authorization: Device <token>` (browsers: see below) |
| Anonymous device | None; only allowed on `anonymous` routes such as pairing             |

The screen WebSocket has the `device` policy: paired devices and users. A connection without a credential gets a `401`.

### Connection headers

Browsers cannot set headers on `new WebSocket(...)`, so every header that a browser client needs also has a query parameter fallback; the header wins when both are present.

| Header            | Query fallback | Description                                                                                |
| ----------------- | -------------- | ------------------------------------------------------------------------------------------ |
| `Authorization`   | see below      | `Bearer <jwt>` (user) or `Device <token>` (paired device); any other scheme is rejected    |
| `X-Device-ID`     | `deviceId`     | Stable device ID, stored in `screens.ConnectionInfo.DeviceID` and on the connection's logger |
| `X-Device-Type`   | `deviceType`   | Hardware (`screen`, `table`, `tablet`, `phone`, `desktop`, `other`; unknown → `other`), stored in `ConnectionInfo.Hardware`. Metadata only |
| `X-Connection-ID` | —              | Planned: a UUID for tracking/telemetry per connection — not yet read by the handler        |

#### Browser credentials

A browser can't send `Authorization`, so a user JWT is also read from two browser-friendly places. `authentication.BearerFromHeaders` checks, in order:

1. `Authorization: Bearer <jwt>`
2. A `Sec-WebSocket-Protocol` entry `mechanus.bearer.<jwt>`. The client's `WebsocketHandler` opens the socket with `new WebSocket(url, ["mechanus.v1", "mechanus.bearer.<jwt>"])`; the server always selects `mechanus.v1`, so the token is never echoed back.
3. The `access-token` cookie, holding the URL-encoded `Bearer <jwt>` the client stores after login. Browsers send it on the upgrade request automatically.

A paired device in a browser passes its device token as a `Sec-WebSocket-Protocol` entry `mechanus.device.<jwt>`, in the same way. A device token is looked for first (`authentication.DeviceTokenFromHeaders`), so a browser that is a paired device stays that device when a user logs in on it.

A query parameter is deliberately not supported: URLs end up in logs and history. Cookie-based auth is safe from cross-site WebSocket hijacking only because `coder/websocket` rejects an `Origin` that doesn't match the `Host` by default — keep that check if `acceptOptions` ever sets `OriginPatterns`.

The route policy runs before anything else and the handler only creates the screen once the WebSocket is accepted, so failed or unauthenticated requests leave nothing behind.

### Message framing

Messages are proto3-encoded (`screens/v1`). The server sends `ServerMessages` (a batch of `ServerMessage`); the client sends `ClientMessages` (a batch of `ClientMessage`).

Request/response correlation: if a `ClientMessage` carries a non-empty `id` field, the server echoes it in all `ServerMessage` responses for that request.

### Supported client messages

| Message type          | Description                                                |
| --------------------- | ---------------------------------------------------------- |
| `Ping`                | Keep-alive / latency check                                 |
| `InitialSetupRequest` | Sent on connect; server responds with initial screen state, plus the splash screen while the screen has not been instructed (view `blank`) |
| `MoveEntity`          | Move a token on the battle map the screen shows (entity ID, top left corner in grid units). Logged in users who control the entity, and GMs |
| `SetCamera`           | Pan / zoom the battle map the screen shows (center in grid units, zoom between 0.1 and 10). Users and the screen's own device |

Play actions (`MoveEntity`, `SetCamera`) are handed to the `screens.SceneController` set on the `ScreenManager` (`infrastructure/outputs/screen.Controller`), which validates them and applies them to the active scene through `SceneService`. They need the screen to show a battle map of the active scene. GMs may move every token; other users only the tokens in whose `controlled_by` they are, and none while the GM has locked movement (`SceneService.SetEntityControllers` / `SetMovementLock`). A refused action is answered with an `ActionError` carrying the request's `id`; the connection stays open. A move is sent to every screen showing a battle map of the scene as an `EntityUpdate`, a camera change as a `camera_update` to every screen bound to the same target; both are kept in the scene's state, see [scenes.md](./scenes.md#entities). A paired device can only pan and zoom: touch control per device is not built yet. The device view (`/views/devices/`) lets a logged in user drag tokens (snapped to the grid), drag the map to pan and use the wheel to zoom.

### Server messages

| Message                                | Description                                                                                |
| -------------------------------------- | ------------------------------------------------------------------------------------------ |
| `InitialSetupResponse`                 | Answer to `InitialSetupRequest`, carries the screen's current `ScreenState`                |
| `ScreenState`                          | Full snapshot; the client replaces everything it renders. Sent by `ScreenHandler.SetState` |
| `EntityUpdate`                         | Add or replace one entity in a layer (token moved, revealed, spawned)                      |
| `EntityRemove`                         | Remove one entity from a layer                                                             |
| `Camera` (`camera_update`)             | Change the visible part of the view (pan / zoom)                                           |
| `SplashScreen`                         | Show / hide the title card                                                                 |
| `SceneChange` / `SceneChangeCompleted` | Scene load started / finished                                                              |
| `Ping`                                 | Broadcast of a client ping                                                                 |
| `ActionError`                          | A play action of this client was refused (code + reason)                                   |

`ScreenState` (`screens/v1/state.proto`) is what the Pixi.js renderer draws:

| Field           | Content                                                                                                                                                   |
| --------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `view`          | `ViewKind` (battlemap, scenery, infoboard, custom, splash, blank), its `Asset`, `component`, `params` and `overlay`s — mirrors `scenes.ScreenInstruction` |
| `layer`         | Ordered layers (bottom first), by `LayerKind`. Image: asset, position, size, opacity. Entities: `Entity` (id, name, `EntityKind`, asset, position / size in grid units, rotation, hidden) and `InstanceGroup` (one asset at many positions) |
| `grid`          | Offset, cell size (in pixels of the view's asset), whether lines are shown and their colour                                                               |
| `camera`        | Center (grid units) and zoom                                                                                                                              |
| `environment`   | In-game time, background colour, light intensity                                                                                                          |
| `splash_screen` | Optional title card                                                                                                                                       |

The server-side model is `engine/screens/state`; `ScreenState.ToProto()` converts it. `EntityUpdate` and `camera_update` are sent for token and camera moves (`ScreenHandler.MoveEntity` / `SetCamera`, which also update the screen's state so a later connection gets them); `EntityRemove` is defined but nothing sends it yet, as reveal / hide / remove re-send the battle map. Fog of war and walls are not in the model yet; they are added as battle map layer kinds with the feature that needs them (see [scenes.md](./scenes.md#screens--views)).

### Server-side flow

`infrastructure/transport/http.WebsocketSplitter` intercepts HTTP requests with `Upgrade: websocket` before they reach the ConnectRPC router, handing them to `infrastructure/transport/websocket.WebsocketHandler`.

The route's policy (`http.RequirePolicy`) resolves the connection's identity and checks it. The handler then checks the device ID against a device token, resolves the screen ID (the device ID), and registers the connection with `engine/screens.ScreenManager`. The `ScreenHandler` for that screen ID manages the listener set and broadcasts state to all connected clients for that screen.

Every connection gets its messages in the order they were produced. `Broadcast` and `ScreenConn.Send` only queue a message, which a single writer per connection then writes, so a slow client never holds up the sender. The `ScreenHandler` queues state changes under the same lock that guards the state, including the `InitialSetupResponse`, so an older state can't overtake a newer one. A connection that has 256 messages waiting is closed with `1013` (try again later), and one whose write fails or takes longer than 10 seconds is dropped; the client reconnects and gets the current state with its initial setup.

### Scene assets

Scene assets (maps, images, video) are served by `infrastructure/assets.Store` under `/assets/`: scene assets from `<app config dir>/scenes/<scene id>/...` (referenced relative to the scene folder, `maps/cave.webp`), shared assets from `<app config dir>/shared/...` (referenced as `shared:/monsters/goblin.png`). The screen driver resolves references to URLs with a content hash (`?v=<hash>`); versioned requests are served `Cache-Control: immutable`. Only files inside a scene folder or the shared folder are served, never scene configs (`scenes/<id>.yaml`), battle map files (`*.map.json`, which the server reads itself) or other config files. Responses carry the media type of the extension, `Content-Security-Policy: sandbox` and `X-Content-Type-Options: nosniff`, as uploaded files share the origin of the web client.

`infrastructure/assets.Manager` changes the files: it lists, saves, renames and deletes the images and videos in one scene folder or the shared folder, confined to that folder. `AssetService` exposes listing, renaming and deleting. Uploading is `POST /api/assets/upload?scene_id=<id, empty for shared>&path=<path>` with the file as body (`transport/http.AssetUploadHandler`), so large videos are streamed to disk. It needs a user access token in the `Authorization` header, cookies are ignored. The answer is `201` with an `UploadAssetResponse` as proto JSON, or a plain text error: `400` invalid path or empty file, `401` / `403` not allowed, `404` unknown scene, `409` name in use, `413` over `assets.max-upload-size-mb`, `415` not an image or video.

## Static file serving

The compiled SvelteKit SPA is embedded in release binaries and served as static files from the folder configured via `--server.static.folder` (default: `web`, created and filled with the embedded client when missing; see `server/infrastructure/webclient`). Any request not matched by ConnectRPC or WebSocket routes falls through to this file server. This means the Go server is the only process needed in production — no separate frontend server required.
