# OpenSpec

Mechanus plans features with [OpenSpec](https://github.com/Fission-AI/OpenSpec) (spec-driven workflow). This file also holds the [milestones](#milestones): the order changes are built in.

- [`specs/`](./specs/) — what the system does **today**, one folder per capability. Requirements use SHALL / MUST, each with `#### Scenario:` WHEN / THEN cases.
- [`changes/`](./changes/) — work **still to build**. Each change has a `proposal.md` (why / what / milestone), delta specs under `specs/` (`## ADDED Requirements` etc.), an optional `design.md` (decisions and open questions) and a `tasks.md` checklist.
- [`changes/archive/`](./changes/archive/) — finished changes. Archiving merges a change's deltas into `specs/`.
- [`config.yaml`](./config.yaml) — project context and rules that guide the workflows.

## Location

The CLI always looks for a folder named `openspec/` by walking up from the current directory, so the root here is `docs/`. Run the CLI from `docs/`, or use the just module from the repo root:

```bash
just spec list        # open changes and task progress
just spec specs       # capabilities
just spec show add-player-view
just spec validate    # --all --strict
just spec new add-dice-tray
just spec archive add-player-view
just spec skills      # regenerate the Claude Code skills into the repo-root .claude/skills
```

## With Claude Code

The OpenSpec skills are committed in `.claude/skills/openspec-*` (and `.agents/skills/`): `/openspec-propose`, `/openspec-explore`, `/openspec-apply-change`, `/openspec-update-change`, `/openspec-sync-specs`, `/openspec-archive-change`. The skills run `openspec` commands, which must run from `docs/`.

Lifecycle: propose (or pick an existing change) → apply (work through `tasks.md`) → archive (deltas merge into `specs/`, and the change comes off the milestone list below).

Work left for later goes into an open change before the PR is opened, and unfinished items move to one before archiving: see [Deferred work](../../CLAUDE.md#deferred-work).

CI: [`openspec-checks.yaml`](../../.github/workflows/openspec-checks.yaml) runs `openspec validate --all --strict` on PRs that touch `docs/openspec/`, with the CLI version pinned there.

Requires the OpenSpec CLI (`npm install -g @fission-ai/openspec`, or the standalone installer from openspec.dev). Telemetry is turned off in the just recipes (`OPENSPEC_TELEMETRY=0`).

## Milestones

What still has to be built to get Mechanus from "foundation" to "the whole game room runs from the browser". Milestones are ordered by dependency, not by date. Each proposal names its milestone, and so does the `goal` in its `.openspec.yaml`. When you add or archive a change, update this list; mark a milestone done once it has no open changes.

```ascii
 M0 Foundation ──► M1 First scene ──► M3 Live play ──► M5 Sessions & campaigns
                        │                 ▲
                        ├──► M2 Authoring ┘
                        │
                        └──► M4 The room comes alive

 M6 Polish & release runs alongside everything
```

### M0 — Foundation

**Goal**: the building blocks every later milestone relies on: server, auth, transport, the scene model. Done, except:

- [`move-security-checks-into-handlers`](./changes/move-security-checks-into-handlers/): move the screen WebSocket's policy into its handler (the rest is done)

### M1 — First scene on the table

**Goal**: the GM picks a scene and a TV registered as a device shows its battle map or scenery; switching variant updates the TV. **Done.**

### M2 — Scene authoring

**Goal**: a GM can create and edit scenes, variants and the room setup from the app, and import existing maps, without touching JSON files.

- [`add-scene-editor`](./changes/add-scene-editor/): scene and room editors, preview
- [`add-map-import`](./changes/add-map-import/): Universal VTT and Dungeondraft (texture port, layers over shared textures)
- [`add-content-packs`](./changes/add-content-packs/): drop in a folder with scenes, tokens and images
- Scene state keyed by campaign + scene: part of [`add-campaign-sessions`](./changes/add-campaign-sessions/) (M5)

### M3 — Live play on the battle map

**Goal**: a full combat encounter can be run on the table: tokens move, fog is revealed, initiative is tracked, and players see only what they should.

- [`add-game-primitives`](./changes/add-game-primitives/): resource bars, conditions, initiative, stats, initiative / portrait overlays
- [`add-campaign-journal`](./changes/add-campaign-journal/): campaign journal with player notes
- [`add-info-board-view`](./changes/add-info-board-view/): journal entries and handouts on a room screen, after `add-campaign-journal`
- [`add-player-view`](./changes/add-player-view/)
- [`add-screen-touch-input`](./changes/add-screen-touch-input/)
- [`add-character-portraits`](./changes/add-character-portraits/): GM-chosen character art over any view
- [`add-token-definitions`](./changes/add-token-definitions/): reusable tokens with looks: shared, per character or per scene
- [`add-token-art`](./changes/add-token-art/): change a token's art during play, after `add-token-definitions`

### M4 — The room comes alive

**Goal**: activating or switching a scene also sets the lights, starts the right music, and triggers custom devices. The driver framework, device statuses and MQTT are done. No fixed order between integrations. Native light drivers (Hue, Home Assistant, Matter) come later, see the [Parking lot](#parking-lot).

- [`add-spotify-music-driver`](./changes/add-spotify-music-driver/): open question on OAuth without a public callback URL
- [`add-apple-music-driver`](./changes/add-apple-music-driver/)
- [`add-event-api`](./changes/add-event-api/): open question on token scopes
- [`handle-released-targets`](./changes/handle-released-targets/): open question on what reset and stop do for lights and custom devices

### M5 — Sessions & campaigns

**Goal**: campaigns, players and sessions are managed in the app, and a campaign's session continues exactly where it left off. Campaign management is done.

- [`add-campaign-sessions`](./changes/add-campaign-sessions/): session per campaign, active scene survives restarts

### M6 — Polish & release

**Goal**: someone else can install Mechanus on a home network and use it. Packaging, the about page, macOS paths and the client UI polish are done.

- [`add-client-server-discovery`](./changes/add-client-server-discovery/)
- [`add-user-documentation`](./changes/add-user-documentation/)
- [`docs-site`](./changes/docs-site/): GitHub Pages docs site (SvelteKit), docs reorganised by audience, `config schema` command and config builder

### Parking lot

Changes that don't belong to a milestone yet.

- [`widen-gm-access`](./changes/widen-gm-access/): GMs delete any campaign, client role checks follow the hierarchy, `device` not assignable
- [`add-map-walls-and-lights`](./changes/add-map-walls-and-lights/): wall, door and light layers, kept when importing maps; waits on a feature that uses them
- [`add-terrain-blending`](./changes/add-terrain-blending/): blend the edges between terrain textures of imported Dungeondraft maps
- [`improve-dungeondraft-render`](./changes/improve-dungeondraft-render/): cave, tiles, paths, water, texts and shadows when importing Dungeondraft maps
- [`fix-client-startup-races`](./changes/fix-client-startup-races/): input lost before the client has started, login pages ignore the refresh token
- [`fix-known-small-issues`](./changes/fix-known-small-issues/): concurrent writes on SQLite fail, the client only works on port 8080
- [`extend-observability`](./changes/extend-observability/): own metrics and a dashboard, tests that fail on browser errors, one user key in the logs
- [`speed-up-ci`](./changes/speed-up-ci/): Playwright and arm64 image build times
- [`push-device-statuses`](./changes/push-device-statuses/): push device status changes to the GM view instead of polling
- [`add-custom-overlay`](./changes/add-custom-overlay/): draw `custom` overlays on screens
- [`add-hue-light-driver`](./changes/add-hue-light-driver/), [`add-home-assistant-light-driver`](./changes/add-home-assistant-light-driver/), [`add-matter-light-driver`](./changes/add-matter-light-driver/): native light integrations, moved out of M4 to be built later
- [`update-vulnerable-dependencies`](./changes/update-vulnerable-dependencies/): open Dependabot alerts and pending `go fix` rewrites
- [`unpin-otelhttp`](./changes/unpin-otelhttp/): `otelhttp` is held at 0.72.0, as newer versions record query strings in traces
