# Server Architecture

The server is a single Go binary built around Clean Architecture. Code is split into four packages that correspond to the classic layers, plus a CLI entry point.

## Layers

```ascii
server/
├── cmd/              CLI entry points (Cobra commands)
├── engine/           Domain layer — core rules, no external deps
├── application/      Use-case layer — orchestrates domain + ports
├── components/       Composition root — wires everything together (DI container)
├── infrastructure/   Adapters — persistence, transport, auth, telemetry, …
└── pkg/              Shared utilities (no domain knowledge)
```

The linter checks these boundaries (`depguard` in `server/.golangci.yml`): `pkg` imports no other layer, `engine` no `infrastructure`, `application` or `proto`, and `infrastructure` no `application`. Adapters that still import `application` fail the linter until [`untangle-server-flow`](../openspec/changes/untangle-server-flow/) is done.

### engine — domain

Pure domain logic. Zero imports from infrastructure. Current domains:

- `engine/authentication/roles` — the roles, which role includes which, and role checks
- `engine/devices` — devices, device kinds, integration identifiers, and the room (target → device bindings)
- `engine/resources` — IDs of resources in a content pack, references to shared assets
- `engine/scenes` — scene model: `Config` (authored, from file storage), `State` (runtime, saved in the database), `Scene` (both), per-target instructions, transitions (see [scenes.md](./scenes.md))
- `engine/screens` — who is connected to a screen (`ConnectionInfo`) and who may open it. What fog hides is in `engine/scenes`

### application — use cases

Orchestrates flows by combining engine rules with what `infrastructure` offers. The database is used directly, through the repositories and models of `infrastructure/persistence`. Devices, files and other outside systems go through ports: interfaces defined here and implemented in `infrastructure`.

Every service has a package of its own in `application/services/`. Where the name of one collides with a package of `engine`, it is imported as `appscenes` or `appdevices`:

- `services/users` — user CRUD, password handling
- `services/campaigns` — campaign CRUD, who is in a campaign and who may see and manage it, its distance settings
- `services/journals` — the journal of a campaign: entries and notes, and who may see and change them (`Access`)
- `services/scenes` — `SessionHandler`: keeps which campaign is being played. `SceneService`: switches campaign, loads / exits scenes (restoring and saving their state), switches variants, and dispatches instructions to `OutputDriver`s
- `services/devices` — `Service`: pairing devices, and the room with the paired devices bound in it. `Monitor`: tracks the health / connection status of every device, limits how long an instruction can take
- `services/characters` — characters and their tokens, and who may see and change them (`Access`)
- `services/invites` — single use invites to create an account
- `services/authoring` — editing scene and room files
- `services/mapimport`, `services/textureport` — importing maps and textures
- `services/updates` — tells open pages what to read again

Next to them, `application/observability` holds the span attributes and device metrics that services share, `application/events` the event bus, and `application/initialization` creates the admin account on the first start.

#### How services work together

A service calls another one when it needs the answer. When something happened that others may want to react to, it raises an event on the event bus (`application/events`) and doesn't know who listens. The rules are in [CLAUDE.md](../../CLAUDE.md#key-conventions), "Between services".

```mermaid
flowchart LR
  invites["invites"] --> users["users"]
  invites --> campaigns["campaigns"]
  scenes["SceneService"] -->|"entries for info boards"| journals["journals"]
  scenes -->|"how distance is measured"| campaigns
  scenes -->|"tokens"| characters["characters"]
  scenes --> drivers["OutputDriver, BattleMapDriver"] --> devices["devices"]
```

The events are below. How a scene change goes from the GM to the devices and pages is in [order and waiting](./scene-service.md#order-and-waiting), what the pages do with it in [updates](./communication/updates.md).

#### Event bus

<!-- go-document-it: generated from server/application/events/eventbus.go (EventBus); edit the Go comment instead of this section -->

EventBus groups the events by what they are about. Every event is raised by one service, after the change was made.
A service gets only the group it raises, in its constructor, and doesn't know who listens.

| Event | Raised by | Called | Value |
| --- | --- | --- | --- |
| `Campaigns.AfterEdit` | `campaigns.Service` | after a campaign was created, changed or deleted, or its members changed | what was done |
| `Campaigns.AfterUpdate` | `campaigns.Service` | after a campaign was changed | campaign ID |
| `Campaigns.AfterDelete` | `campaigns.Service` | after a campaign was deleted | campaign ID |
| `Campaigns.AfterMembersChange` | `campaigns.Service` | after a player was added to or removed from a campaign | campaign ID |
| `Characters.AfterEdit` | `characters.Service` | after a character was created, renamed or deleted, or its token changed | what was done |
| `Characters.AfterTokenChange` | `characters.Service` | after a character's token changed or the character was deleted | character ID |
| `Journals.AfterEdit` | `journals.Service` | after an entry was created, changed, hidden, unhidden or deleted | what was done |
| `Journals.AfterChange` | `journals.Service` | after an entry was created, changed, hidden or deleted | campaign ID |
| `Journals.AfterNotesChange` | `journals.Service` | after a note was written, changed or deleted | campaign ID |
| `Messages.AfterReceive` | `eventapi.Messages` | after an external client sent a message to the GM | the message |
| `Scenes.AfterLiveChange` | `SceneService` | after anything of the scene being played changed, before waiting for the devices | `LiveChange`: campaign ID, and whether only the battle map changed |
| `Scenes.AfterSceneChange` | `SceneService` | after the active scene or variant changed and the devices were instructed | the transition |
| `Sessions.AfterSwitch` | `SessionHandler` | after another campaign is being played, or none anymore because it was deleted. Not when the server resumes one on startup | the old and new campaign ID |

Every event is a list of hooks (`events.Hooks`): there is no queue, and nothing is kept for later. The hooks run one
by one in the goroutine of the change, so a slow one holds up the caller. They return no error: whoever reacts logs its
own failures.

Register while wiring the application, before it serves requests. The lifecycle disposes the bus after the server has
stopped.

#### Who listens to which event

<!-- go-document-it: generated from server/components/events.go (ConnectEvents); edit the Go comment instead of this section -->

ConnectEvents lets the services listen to the event bus. Output drivers that listen are registered in
`createDispatcher`.

	Campaigns    AfterMembersChange ──┐
	             AfterDelete        ──┤
	             AfterUpdate        ──┤
	Characters   AfterValuesChange  ──┤
	Journals     AfterChange        ──┼──► updates.Service ──► pages WebSocket: what to read again
	             AfterNotesChange   ──┤
	Scenes       AfterLiveChange    ──┘

	Scenes       AfterLiveChange    ─────► Autosaver ──► database: the state of the active scene

	Campaigns    AfterUpdate        ──┐
	             AfterDelete        ──┤
	Journals     AfterChange        ──┼──► SceneService ──► Dispatcher ──► devices: screens, lights, ...
	Characters   AfterTokenChange   ──┤
	             AfterValuesChange  ──┘

	Scenes       AfterSceneChange   ─────► MQTT driver ──► broker: the scene event

	Sessions     AfterSwitch        ─────► no pages or devices: a switch raises AfterLiveChange as well

	Messages     AfterReceive       ─────► updates.Service

	AfterEdit of campaigns,
	characters, journals        ──┐
	Scenes       AfterSceneChange ──┼──► audit.Log ──► files: the audit log of the campaign
	Sessions     AfterSwitch    ──┤
	Messages     AfterReceive   ──┘

	every event but AfterEdit       ─────► eventapi.Hub ──► clients of the event API

The result must not depend on the order of registration. The pages come before the devices, so they don't wait for
those.

The screens don't get their state over the bus. Their WebSocket is an output device, which needs its instructions in
order and returns errors.

### The path of a play action

What comes in from a screen and what goes out to it don't run through each other. Both sides are in
`transport/screens`, and the output driver only uses the outgoing one.

```mermaid
flowchart TB
  subgraph incoming["coming in"]
    screenIn["screen"] --> socket["WebSocket"] --> connIn["ScreenConn"]
    connIn --> messages["MessageHandler<br/>decodes, a span per message"]
    messages --> controller["Controller<br/>role checks, picks the use case"]
    controller --> service["SceneService<br/>under one lock: touch rules, control, the change"]
  end
  subgraph outgoing["going out"]
    dispatcher["Dispatcher<br/>a queue per device"] --> driver["outputs/screen.Driver"]
    driver --> handler["ScreenHandler"] --> connOut["ScreenConn"] --> screenOut["screen"]
  end
  service --> dispatcher
```

A refused action goes back the same way it came: the use case returns an error, `Controller` turns it into a code, and
`MessageHandler` queues an `ActionError` for the connection.

### infrastructure — adapters

All technical adapters. See dedicated sub-docs for detail:

| Package               | Responsibility                                                 | Doc                                                                       |
| --------------------- | -------------------------------------------------------------- | ------------------------------------------------------------------------- |
| `authentication`      | JWT issuance & validation, RSA key management, JTI service     | [authentication.md](./authentication.md)                                  |
| `config`              | Viper-based config loading                                     | [../../configuration/config-file.md](../configuration/config-file.md)     |
| `config/configfile`   | Decodes authored YAML / JSON files (version, migrations)       | [scene-service.md](./scene-service.md#storage-layout)                     |
| `config/paths`        | Config, state and user data folders per platform               | —                                                                         |
| `events`              | The hooks the events of the event bus are made of              | —                                                                         |
| `health`              | `/health` and `/ready` HTTP endpoints                          | —                                                                         |
| `lifecycle`           | Ordered AfterInitialize / BeforeShutdown / AfterShutDown hooks | —                                                                         |
| `logging`             | Charm.sh structured logger + HTTP middleware                   | —                                                                         |
| `persistence`         | GORM + SQLite/Postgres/MySQL; auto-migrations; repositories    | [database.md](./database.md)                                              |
| `persistence/stores/keyvalue` | Generic key-value storage in the database                      | —                                                                         |
| `persistence/stores/scenestore` | Scene config (file storage) and scene state (database) stores  | [scene-service.md](./scene-service.md#storage-layout)                     |
| `telemetry`           | OpenTelemetry setup (traces, logs, metrics); HTTP middleware   | [../../configuration/opentelemetry.md](../configuration/opentelemetry.md) |
| `transport/cors`      | CORS middleware                                                | —                                                                         |
| `transport/grpc`      | gRPC interceptors                                              | [communication.md](./communication/README.md)                                    |
| `transport/http`      | WebSocket splitter                                             | [communication.md](./communication/README.md)                                    |
| `transport/http/routers` | Options to build the HTTP router with                          | [communication.md](./communication/README.md)                             |
| `transport/http/servers` | `net/http` server wrapper with graceful shutdown               | —                                                                         |
| `transport/http/web`  | Embedded web client, installed into the static folder          | [communication.md](./communication/README.md)                             |
| `transport/mdns`      | mDNS LAN discovery                                             | [mdns.md](./mdns.md)                                                      |
| `transport/screens`   | The screen connections: state going out, messages and play actions coming in | [communication.md](./communication/README.md)                                    |
| `transport/websocket` | WebSocket upgrade, screen access, updates for pages            | [communication.md](./communication/README.md)                                    |
| `vttrpg`              | Reads Universal VTT and Dungeondraft maps, and ports Dungeondraft textures       | [../../configuration/battle-maps.md](../configuration/battle-maps.md)     |

### components — composition root

`components.BuildServer` is the single place where all layers are wired together. It reads config, constructs every infrastructure object, injects dependencies into application services, and returns a `ServerComponents` struct. Nothing else reaches across layer boundaries.

## Startup & shutdown lifecycle

```ascii
cmd/server.go
  └─► components.BuildServer(ctx)
        └─► cmpts.Components.AfterInitialize(ctx)   // DB migrations, key loading, …
  └─► server.Listen()                                // in the background, a failure (port in use, bad certificate) starts the shutdown and exits non-zero
  └─► <-ctx.Done()                                   // wait for SIGINT / SIGTERM
  └─► cmpts.Components.BeforeShutdown(ctx)           // drain / unregister
  └─► server.Shutdown(ctx)                           // graceful HTTP shutdown (1 min timeout)
  └─► cmpts.Components.AfterShutDown(ctx)
  └── cmpts.Components.ShutdownCleanup(ctx)
```

## HTTP handler stack

From outermost (first to receive a request) to innermost:

```ascii
Logging middleware
OpenTelemetry trace middleware
WebSocket splitter          ← upgrades go to WebSocket router; everything else falls through
CORS middleware
  ├── WebSocket router       (screen WebSocket connections)
  └── HTTP mux
        ├── ConnectRPC handlers  (Login, User, gRPC health, gRPC reflect)
        ├── /health, /healthz    (HTTP health)
        ├── /ready,  /readyz     (HTTP readiness)
        └── /                   (static file server — compiled SvelteKit SPA)
```
