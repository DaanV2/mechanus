# Communication & Protocols

Mechanus talks to its clients and devices over a few channels. All but MQTT run on the same HTTP/2 listener; MQTT goes out to a broker you run yourself.

| Channel | Used for | Page |
| --- | --- | --- |
| ConnectRPC (gRPC) | Request / response: login, users, campaigns, scene control, devices, assets | [connectrpc.md](./connectrpc.md) |
| WebSocket for screens | The continuous screen state stream to every GM, player and device / TV view, and the play actions on it | [websocket.md](./websocket.md) |
| WebSocket for pages | Telling an open page what changed, so it reads that again | [updates.md](./updates.md) |
| WebSocket for the event API | JSON events and commands for third party software, with API tokens | [api/events.md](../../api/events.md) |
| HTTP | Scene assets (served and uploaded), and the compiled web client | [assets.md](./assets.md), [Static file serving](#static-file-serving) |
| MQTT | Instructions and scene events for custom devices (fog machines, props), and the server's availability | [mqtt.md](./mqtt.md) |

Browsers use all but MQTT, which is for hardware and other software on your network. The proto files in `server/proto/` are the contract for ConnectRPC and the WebSockets, see the [architecture overview](../README.md).

## Static file serving

The compiled SvelteKit SPA is embedded in release binaries and served as static files from the folder configured via `--server.static.folder` (default: `web`, created and filled with the embedded client when missing; see `server/infrastructure/transport/http/web`). Any request not matched by ConnectRPC or WebSocket routes falls through to this file server. This means the Go server is the only process needed in production — no separate frontend server required.
