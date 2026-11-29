# Client Architecture

The client is a SvelteKit SPA compiled to static files and served by the Go server. It uses [Pixi.js](https://pixijs.com/) for 2D canvas rendering on screen views and [ConnectRPC](https://connectrpc.com/) for gRPC calls to the server.

## View types

There are three distinct views a browser client can render, determined server-side based on the screen ID assigned to the connection:

| View        | Route                | Purpose                                                |
| ----------- | -------------------- | ------------------------------------------------------ |
| GM view     | `/views/game-master` | Dashboard for controlling scenes, tokens, and maps     |
| Player view | `/views/players`     | Player perspective with limited visibility             |
| Device view | `/views/devices`     | Fullscreen Pixi.js battle map for a TV or table screen |

View assignment: when a client connects over WebSocket it sends an `InitialSetupRequest`; the server responds with the screen state for that screen ID. See [communication.md](./communication.md).

## Rendering

**SvelteKit + Svelte** for all non-canvas views (GM dashboard, campaign management, login, etc.). Styled with TailwindCSS and Flowbite-Svelte components.

Every page is prerendered (`adapter-static`), so dynamic route segments like `/campaigns/[id]` are not available. Detail pages take their id as a query parameter instead and read it client side in `onMount`, e.g. `/campaigns/view/?id=<uuid>`.

**Pixi.js** for the device/TV view and any canvas-based 2D rendering. Screens are drawn by `lib/2d/screen-renderer.ts`: every frame its Pixi ticker applies a new state or resize, loading the new state's textures while the old one stays on screen. `lib/2d/layers/` holds what it draws: the battle map's image layers, grid and entity layers (each instance group is a `ParticleContainer`), scenery backdrops and overlays. Fog of war is added as a layer in [M3](../openspec/README.md#m3--live-play-on-the-battle-map).

## Keeping screens awake

While the device view is open, `lib/devices/wake-lock.ts` asks the browser not to dim or sleep the screen:

- In a secure context (HTTPS, or `localhost`) it takes a [Screen Wake Lock](https://developer.mozilla.org/en-US/docs/Web/API/Screen_Wake_Lock_API), and takes it again when the browser releases it, for instance after the page was hidden.
- Over plain HTTP, or when the lock is refused, it plays `keep-awake.webm` behind the page: a bundled 4 second clip (black VP9 video, silent Opus audio) made by `scripts/generate-keep-awake-video.mjs`. The video fills the viewport, as Chromium ignores a small or hidden muted video, and rewinds itself instead of using `loop`, which Safari lets the screen sleep through.
- The video starts muted, which autoplay policies allow. The first input unmutes it (Safari needs a video with sound) and retries whatever was refused before.

A browser can't promise either: a TV's own screensaver or power saving may ignore both, and Safari needs one tap on the screen over plain HTTP.

## Server communication

See [communication.md](./communication.md) for the full protocol details. From the client side:

- `lib/api/` — ConnectRPC transport and generated service clients (login, user management)
- `lib/networking/websocket.ts` — WebSocket connection lifecycle
- `lib/networking/server-events.ts` — handles incoming `ServerMessage` batches

Proto-generated TypeScript types in `src/proto/` are shared between both channels.

## Authentication

JWTs issued by the server are stored client-side and attached to ConnectRPC requests. Devices (planned) generate and persist a device ID, send it with their device type as `deviceId` / `deviceType` query parameters on the WebSocket (browsers can't set `X-Device-ID` / `X-Device-Type` headers there), and get a device token by pairing: the device page `/devices/pair` shows a 4-digit code that an admin types in on `/devices`. See [authentication.md](./authentication.md#device-authentication).

## Build toolchain

| Tool              | Role                                                     |
| ----------------- | -------------------------------------------------------- |
| SvelteKit         | Framework + static site generation                       |
| Vite              | Build tool                                               |
| TypeScript        | Type safety                                              |
| TailwindCSS       | Utility CSS                                              |
| Flowbite-Svelte   | Component library                                        |
| ESLint + Prettier | Linting & formatting                                     |
| Playwright        | Browser tests + integration tests                        |
| Buf               | Generates TypeScript proto bindings from `server/proto/` |
