# ConnectRPC (gRPC)

Used for request/response flows: login, user management, campaign CRUD, scene control.

**Proto definitions:** `server/proto/` compiled with [Buf](https://github.com/bufbuild/buf). Generated Go code (server) and TypeScript stubs (client, `src/proto/`) are both produced from the same sources.

Current services:

| Service           | Proto package  | Purpose                                                                     |
| ----------------- | -------------- | --------------------------------------------------------------------------- |
| `LoginService`    | `users/v1`     | Authenticate and issue JWTs                                                 |
| `UserService`     | `users/v1`     | User CRUD, list accounts (GMs get names without roles), admin password reset |
| `CampaignService` | `campaigns/v1` | Create, get, list, update and (soft) delete campaigns, and list / add / remove their players. Members and GMs see a campaign; its owner (creator) and GMs manage it; players can leave |
| `CharacterService` | `campaigns/v1` | Characters of a campaign: create, list (of one campaign, all for a GM, or only your own), get one, rename, delete, set the looks of its token, list and delete the images uploaded for it |
| `JournalService`  | `campaigns/v1` | Journal of a campaign: GMs create, change, hide and delete entries; members read the visible ones and write private or shared notes, see [journal](../../journal.md) |
| `SceneService`    | `scenes/v1`    | GM scene control: list scenes, switch the campaign being played, activate a scene, switch variant, get the active scene with its entities, reveal / hide / spawn / remove / move entities, link them to characters, place characters on the map, set who controls them, lock player movement, show a journal entry on the info boards, reset a scene to its config, the status of the room's devices (GM) |
| `TokenService` | `tokens/v1` | List, save and delete shared tokens (GM only) |
| `DeviceService`   | `devices/v1`   | Pair a device (server stream) and refresh its tokens without a login; confirm a pairing, list, revoke and bind devices as an admin |
| `AuthoringService` | `scenes/v1`   | Read and write the scene and room files, delete scenes, and preview a scene without instructing devices (GM) |
| `AssetService`    | `assets/v1`    | List, rename and delete scene and shared assets (GM). Uploads are plain HTTP, see [scene assets](./assets.md) |
| `IntegrationService` | `integrations/v1` | Set up Philips Hue and MQTT: list, save and remove them, find Hue bridges and pair with one (operator). No response holds a secret |

ConnectRPC is called from the browser using either the Connect protocol or gRPC-web over HTTP/2. A gRPC reflection endpoint and gRPC health endpoint are available for tooling and infrastructure probes.

**Client:** `client/src/lib/api/client.ts` sets up the transport; service-specific files (`users_v1.ts`, `campaigns_v1.ts`, etc.) wrap the generated stubs.

**Server:** `components.CreateRouter` assembles the route table with `infrastructure/transport/http/routers`. gRPC interceptors (logging, auth, telemetry) are wired in `infrastructure/transport/grpc`. Security policies belong in the message handler rather than an interceptor, see [authentication.md](../authentication.md#where-security-checks-go).

