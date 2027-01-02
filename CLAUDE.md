# Mechanus — AI Context

Mechanus is a server-driven UI system for local TTRPG (tabletop RPG) setups. A Go server manages all game state and pushes it to browser clients (GM dashboard, player screens, TV/table battle map display) over ConnectRPC (gRPC) and WebSocket.

The product is built around **scenes**: a scene holds the entities present (players / NPCs / enemies), has variants (time of day, weather, ...) it can transition between, and instructs every device in the room — screens (battle map, scenery, info board, custom views), lights (Hue / Matter / Home Assistant), music (Spotify / iTunes) and custom devices (MQTT / event bus). Read `docs/architecture/scenes.md` before working on scenes, devices, or integrations; its "Status" section lists what is and isn't implemented. Features are planned with OpenSpec in `docs/openspec/` (see its README): `specs/` describes current behaviour, `changes/` holds the work still to build, with open decisions under "Open Questions" in each change's `design.md`. The "Milestones" section of that README is the roadmap, linking every open change; keep it updated when a change is added or archived. The `openspec` CLI only finds its root from inside `docs/`, so run it there or use `just spec <recipe>`.

## Repo layout

```
mechanus/
├── server/       Go server (main codebase)
├── client/       SvelteKit + Pixi.js browser client
├── tests/        Integration tests (Playwright): browser/ and business-rules/
├── docs/         Documentation
│   ├── architecture/   Architecture docs — read these first
│   └── openspec/       OpenSpec specs (current behaviour) and changes (to build)
├── buf.yaml      Proto compiler config (Buf)
└── docker-compose.yaml
```

## Architecture

Read `docs/architecture/README.md` for a full overview. Short version:

- **Server** follows Clean Architecture: `engine` (domain) → `application` (use cases) → `infrastructure` (adapters). `components` is the DI root that wires everything.
- **Client** is a SvelteKit SPA with three view types: GM, player, device/TV. Pixi.js handles 2D canvas rendering. ConnectRPC + WebSocket for server communication.
- **Proto3** is the contract between client and server. Files live in `shared/proto/`, the generated code in `server/proto/` and `client/src/proto/`.
- **Single binary in production**: the Go server serves both the API and the compiled SvelteKit SPA.

Key architecture docs:
- `docs/architecture/scenes.md` — scene / variant / target / room / driver model (the core domain)
- `docs/architecture/scene-service.md` — `SceneService`, the driver framework, scene storage, adding an integration driver or view kind
- `docs/architecture/server.md` — layers, lifecycle, HTTP handler stack
- `docs/architecture/communication/` — ConnectRPC services, WebSocket screen protocol, updates for open pages, scene assets, MQTT
- `docs/architecture/authentication.md` — JWT / JTI / RSA key flow
- `docs/architecture/database.md` — database schema (setting up a backend: `docs/configuration/database.md`)
- `docs/architecture/mdns.md` — LAN discovery
- `docs/architecture/observability.md` — logs, traces and metrics: read before writing server code

## Development

Start everything with Docker (recommended):
```bash
docker compose watch   # auto-rebuilds on change
```

Or run server directly:
```bash
cd server && go run main.go server
```

See `docs/development.md` for the full local dev guide.

## Common commands

The root `.justfile` imports `server/.justfile` and `client/.justfile` as `just` modules
(`mod server`, `mod client`), so all recipes run from the repo root — no `cd` needed.
`just server <recipe>` / `just client <recipe>` run with that directory as cwd, same as
`cd server && just <recipe>`. (`just server::<recipe>` double-colon form also works.)

### Root
```bash
just proto          # regenerate Go + TS code from .proto files
just checks         # proto gen + format + lint + docker build
just binary         # build server binary
just dev            # docker compose watch
```

### Server (`just server <recipe>`)
```bash
just server build          # go build ./...
just server test           # run all tests (Ginkgo, with coverage)
just server test-unit      # only the unit tests next to the code
just server test-component # only server/tests/component
just server test-integration [sqlite|postgres]  # only server/tests/integration, see server/tests/README.md
just server lint           # golangci-lint --fix
just server vet            # go vet
just server vulncheck      # govulncheck (deps + standard library)
just server format         # go fmt
just server checks         # build + vet + test + format + lint + vulncheck + docs
just server documentation  # regenerate the settings reference and docs sections from Go comments
just server documentation-check  # fail on a stale generated section (CI)
just server start-server   # go run main.go server
```

### Specs (`just spec <recipe>`, runs in `docs/`)
```bash
just spec list       # open OpenSpec changes and task progress
just spec specs      # capabilities (current behaviour)
just spec validate   # validate all specs and changes (strict)
just spec skills     # regenerate the OpenSpec skills into .claude/skills
```

### Client (`just client <recipe>`)
```bash
just client build   # production build → output served by Go server
just client dev     # vite dev server
just client lint    # eslint
just client checks  # prettier --write + lint

# Not wrapped by just — run directly in client/:
npm run check       # svelte-check + tsc
```

## Adding a new gRPC service

1. Add `.proto` file in `shared/proto/<domain>/v1/`
2. Run `just proto` from the repo root to generate Go + TypeScript stubs
3. Implement the service interface in `server/application/services/<name>/` or `server/infrastructure/`
4. Register the handler in `server/components/servers.go` (`CreateRouter`)
5. Add client wrapper in `client/src/lib/api/`

## Adding a new database model

1. Create the struct in `server/infrastructure/persistence/models/`
2. Embed `models.Model` for the standard ID/timestamps/soft-delete
3. Add the model to the `ApplyMigrations` call in `server/components/database.go`
4. Add a repository in `server/infrastructure/persistence/repositories/`

## Key conventions

- **Layer boundaries** (checked by `depguard` in `server/.golangci.yml`): `pkg` must not import any other layer, `engine` must not import `infrastructure`, `application` or `proto`, and `infrastructure` must not import `application` (the imports it still has are removed by `untangle-server-flow`). `application` may import `engine`, and uses the repositories and models of `infrastructure/persistence` directly; for devices, files and other outside systems it defines ports (interfaces) that `infrastructure` implements. `components` is the only place that crosses all layers.
- **Between services** (how they fit together: `docs/architecture/server.md#how-services-work-together`):
  - **One owner per piece of data**: don't keep a copy of another service's data, read it when it is needed. If a copy can't be avoided, say in the change's `design.md` why, and what refreshes it.
  - **Dependencies go in the constructor**, no `SetX` afterwards. If that gives a cycle, the responsibilities are split wrong.
  - **Call or hook**: call a service when you need its answer or have to act on its failure. Use an event of the event bus (`application/events`) to tell that something happened, whoever reacts to it. A service gets its group of events in its constructor; who listens is registered in `components/events.go`. No listener interfaces, no hooks on the service itself.
  - **An event says what happened, not what to do about it** (`AfterDelete`, not `ClearInfoBoards`). It must work in any order of registration: a receiver that needs an order takes care of it itself.
  - **Don't hold a lock while waiting for a device or the network.**
  - **One reason to change per service**: before adding a field to a service, check whether it belongs in a type of its own.
- **Scenes — configuration vs state**: authored scene / room configuration (`scenes.Config`, `devices.Room`) is read-only at runtime and comes from file storage; everything that changes during play goes in `scenes.State` and is saved to the database when a scene is loaded or exited. Keep new fields on the right side of that line.
- **Security policies**: enforce them in the message handler, not in an interceptor. Preferably the entry function (`Create(ctx)`) handles the validations and a private variant (`create(ctx)`) does the actual creation of data. See `docs/architecture/authentication.md`.
- **Config**: use Viper config sets (`infrastructure/config`). Add flags to the relevant `*ConfigSet` and register them in the appropriate `cmd/*.go` file.
- **Error handling**: wrap errors with `fmt.Errorf("context: %w", err)`. Use `errors.Join` to combine multiple errors.
- **Logging and tracing**: use `infrastructure/logging` (Charm.sh) and pass `ctx` through. Every server change ships its logs and traces, see [Observability](#observability).
- **Tests**: Ginkgo + Gomega for Go tests, in three kinds (see `server/tests/README.md`): unit tests next to the code, component tests in `server/tests/component` (behaviour of handlers / services; the database is only setup) and integration tests in `server/tests/integration` (what gets stored and read back from the database). Playwright in `tests/`: end-to-end browser tests in `tests/browser`, and permission and visibility rules as Gherkin scenarios in `tests/business-rules` (API only, `Rule:` named after the OpenSpec requirement, see `tests/README.md`).
- **Generated docs**: a markdown section starting with `<!-- go-document-it: generated from ... -->` comes from a Go comment with a `//documentit:markdown` directive. Edit that comment, not the section, then run `just server documentation`. See `docs/development.md`.
- **Proto style**: follow Buf lint rules. Run `just proto-lint` before committing proto changes.

## Observability

Logs and traces are all there is to debug a running game table. They are part of the change, not a later pass: a server change without them isn't done. Examples, naming and levels: `docs/architecture/observability.md`.

Before every commit that changes server Go code, check each new or changed code path:

- [ ] **Logs go through the context**: `logging.From(ctx)` or a package `logging.Prefixed` logger. Package-level `log.*` only in `cmd/`, `scripts/` and setup code without a `ctx` (the linter enforces this one, nothing checks the others).
- [ ] **Spans**: a multi-step use case, a call out of the process (device, broker, ...), background work and each message of a long-lived connection gets one, marked as failed when it fails. HTTP, RPC and database spans are automatic when `ctx` is passed on.
- [ ] **Failures** are logged once, where handled, with the ids needed to find the cause. A client mistake isn't an `Error`.
- [ ] **Changes someone made** (activated, created, deleted, paired, ...) are logged at `Info` with who and what.
- [ ] **No secrets** in logs or span attributes: passwords, hashes, tokens, keys, pairing codes, invite IDs, DSNs, bodies, query strings, SQL values.
- [ ] **Docs**: new metrics, and span names worth searching for, are listed in `docs/configuration/opentelemetry.md`.

In the PR body, say what logs and spans the change adds, or why it needs none.

## Git workflow

- When working on a dedicated branch (i.e. not `main`), always commit your changes once the task is done — don't leave work uncommitted waiting for confirmation.
- Still ask before committing directly on `main`, and never force-push.
- **Update OpenSpec before every PR** — specs describe current behaviour, so they ship in the same PR as the code:
  - Implementing an OpenSpec change: tick the tasks you completed in its `tasks.md`. When every task is done, archive it (`openspec-archive-change` skill, which syncs its delta specs into `docs/openspec/specs/`) and remove it from the Milestones section of `docs/openspec/README.md`; otherwise leave it open and name the remaining tasks in the PR body.
  - Changing behaviour no change covers: update the affected spec in `docs/openspec/specs/` directly.
  - Record everything left for later in an open change (see [Deferred work](#deferred-work)).
  - Run `just spec validate`, commit the result, and link the change from the PR body.
- **Lint before every commit and PR** — CI fails on lint, so run the checks for each part you touched and fix every reported issue first:
  - Server: `just server lint` (runs `go tool golangci-lint`, the version pinned in `server/go.mod` — don't use a globally installed `golangci-lint`, which may not match CI or may crash on this Go version) plus `just server test`, `just server vet`, `just server vulncheck` and `just server documentation-check`.
  - Client: `just client lint` and `npm run check` in `client/`. CI runs the check-only variants (`prettier --check`, `eslint` without `--fix`), so commit whatever `just client lint` rewrites; the generated `client/src/proto/` is left alone.
  - CI layout: `pr.yaml` runs the checks for the changed paths (map in `.github/workflows/changes.yaml`) behind the one required check `✅ PR gate`; `main.yaml` repeats a reduced set; starting `pr.yaml` by hand runs everything. Lint, type check, govulncheck and the generated docs check run once on Linux; build, `go vet` and tests run on Linux, Windows and macOS. A govulncheck hit in the standard library means bumping the `go` directive in `server/go.mod` and `go.work`.
  - Proto: `just proto-lint`.
  - Linter rules worth knowing: Go tests must live in an external `<pkg>_test` package (`testpackage`); expose unexported identifiers to tests through an `export_test.go` in the package itself.

## Deferred work

Work left for later only counts as recorded when an open change in `docs/openspec/changes/` says so. A PR note, commit message, chat reply, TODO comment or "not implemented yet" line in the docs doesn't: nobody plans from those. This applies to every task, with or without an OpenSpec change.

**Record it, on the same branch**, when you:
- leave part of what was asked, or a task in `tasks.md`, undone, or narrow or simplify it (agree that with the user first);
- find a bug, limitation, flaky test or cleanup and don't fix it;
- are about to write "follow-up", "later", "for now", "not yet", "X should cover this" or a TODO.

**Where**, the first that fits:
1. **The change you are implementing**, if it is still part of it: leave its task unticked, or add one. Never tick a partly done task.
2. **Another open change** that covers it (`just spec list`): edit its files, naming it in a PR body is not enough. Add it to `proposal.md`, add a task, and add or adjust a delta spec if behaviour changes. An undecided point goes under "Open Questions" in `design.md`.
3. **A new change** otherwise (`just spec new <name>`): `proposal.md`, `tasks.md`, `goal` in `.openspec.yaml`, and either a delta spec under `specs/` or `skip_specs: true` when no requirement changes (CI, tooling, docs, fixes that restore specified behaviour). Group small related items in one change. Link it from its milestone, or the Parking lot, in `docs/openspec/README.md`.

If something isn't worth recording, fix it now or say that it won't be done and why; don't call it a follow-up.

**Archiving**: nobody picks up work from the archive. First move every unticked task, deferred item and unanswered Open Question to an open change.

Tell the user what you recorded and where, in your final reply and in the PR body.

## Environment variables

See `.env.example`. Key ones:

| Variable | Description |
| --- | --- |
| `SERVER_PORT` | HTTP listen port (default `8080`) |
| `SERVER_STATIC_FOLDER` | Path to compiled SvelteKit output |
| `LOG_LEVEL` | `debug`, `info`, `warn`, `error` |
| `OTEL_ENABLED` | Enable OpenTelemetry tracing |
| `INITIALIZE_ADMIN_USERNAME` / `_PASSWORD` | Seed an admin user on first start |

## Testing

```bash
# Server unit tests
cd server && just test

# Integration tests (requires a running server)
cd tests && npm run test   # browser tests and business rules, see tests/README.md
cd tests && npm run test:rules   # only the business rules, no browser needed
```

Alternative Docker Compose setups for testing different DB backends:
- `docker-compose.sqlite.yaml`
- `docker-compose.postgres.yaml`
- `docker-compose.inmemory.yaml`
