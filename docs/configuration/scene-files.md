# Scene and room files

Scenes and the room are authored configuration: files you write by hand, or with the [editor](#the-editor) in the app. Everything that changes during play is scene state and lives in the database. See [scenes.md](../architecture/scenes.md) for the model behind these files.

## Where they live

```text
<app config dir>/
├── rooms/room.yaml           The room: devices and the targets they serve
├── scenes/
│   ├── tavern.yaml           A scene config, its ID is the file name
│   └── tavern/               The scene's assets, see battle-maps.md
├── shared/                   Assets shared between scenes
└── packs/                    Content packs, see content-packs.md
```

`mechanus config paths` prints the app config dir on your machine, see [config-file.md](./config-file.md).

## Assets

Copy images and videos into those folders, or manage them in the app: **Manage assets** on the game master page. Pick a scene or the shared assets, and a folder such as `maps` or `tokens`. The reference shown next to each file is what a scene or battle map file uses.

- Images (`avif`, `gif`, `jpg`, `jpeg`, `png`, `svg`, `webp`) and videos (`mp4`, `webm`) can be uploaded. Other files in the folders, such as battle map files, aren't listed or changed.
- Files up to 512 MiB can be uploaded, see `assets.max-upload-size-mb` in the [settings](../../server/docs/settings.md).
- Uploading and renaming never replace a file. Delete the old one first.
- Renaming or deleting a file doesn't update the scene and map files that refer to it.
- Names can't start with a dot, start or end with a space, end with a dot, or contain ` : * ? " < > |`. Files with such names are not listed.
- The server needs write access to the app config dir.

## Formats

A file is YAML (`.yaml` or `.yml`) or JSON (`.json`), picked by its extension. Both use the same field names, so any example below can be written either way. Files are read from the top of the `scenes` and `rooms` folders only; sub folders hold assets and files starting with `.` are ignored.

- The scene ID is the file name without extension (`tavern.yaml` is scene `tavern`). IDs may contain letters, digits, `-` and `_`. An `id` field may be left out; when present it must match the file name.
- The room is always `rooms/room.yaml` (or `.yml` / `.json`).
- Only one file per ID: `tavern.yaml` next to `tavern.json` is reported as an error.
- `.dat` files from older versions are no longer read and are reported as an error. Rename them to `.json` and add `"version": 1`.

## Versions

Every file starts with the version of its format:

```yaml
version: 1
```

The current version of both scene and room files is **1**. When the format changes, the version goes up and the server migrates older files in memory when it loads them; loading never rewrites your files; saving one in the [editor](#the-editor) writes it at the current version. A file with a version newer than the server knows, or without a version, is reported as invalid.

## Scene file

```yaml
version: 1
name: Tavern
description: The Prancing Goat, ground floor
default_variant: day                # Optional, variant applied the first time the scene loads

entities:                           # Who / what is present when the scene starts
  - { id: barkeep, kind: npc, name: Barkeep }        # kind: player, npc, enemy or object
  - { id: spy, kind: enemy, name: Spy, hidden: true } # hidden from screens until revealed

instructions:                       # Base instructions per target
  screens:
    table: { view: battlemap, asset: maps/tavern.map.json, overlays: [{ kind: entities }] }
  lights:
    ambient: { on: true, color: "#ffaa55", brightness: 0.6 }
  music:
    music: { action: play, source: "spotify:playlist:...", volume: 0.4 }
  custom:
    fog-machine: { payload: { on: true } }    # Any JSON / YAML, passed through untouched

presets:                            # Optional, named payloads per custom target, see below
  fog-machine:
    - { id: fog-burst, name: Fog burst, payload: { on: true, seconds: 5 } }
    - { id: fog-off, name: Fog off, payload: { on: false } }

variants:                           # Override the base instructions per target
  - id: day
    name: Day
    tags: { time_of_day: day }
    instructions: {}
  - id: night
    name: Night
    tags: { time_of_day: night }
    instructions:
      screens:
        table: { view: battlemap, asset: maps/tavern-night.map.json, overlays: [{ kind: entities }] }
      lights:
        ambient: { on: true, color: "#3344aa", brightness: 0.2 }
```

`view: infoboard` shows the [journal](../journal.md) of the campaign being played. Add `handout: <entry id>` to start with that entry shown in full; the journal page shows each entry's ID to GMs. An entry that is hidden, deleted or of another campaign is not shown.

A light without a `brightness` is off, also with `on: true`. A `color` it leaves out keeps the light's colour. See [lights](./integrations.md#lights).

Durations (`fade` on lights, `cross_fade` on music) are in nanoseconds: `fade: 2000000000` is two seconds.

## Presets

A preset is a payload for a custom target that the GM can send during play, shown as a button in the GM view. Pressing it makes the payload the target's instruction until another preset is pressed, the adjustment is dropped, the variant is switched or the scene is reset, so give a device that acts once an "off" preset too.

- `id` is required and unique within the scene, `name` is optional.
- The target needs a custom instruction in the base `instructions` or in a variant. Put it in the base: dropping the adjustment of a target that no variant or base instructs sends the device nothing.

## Room file

```yaml
version: 1
name: Living room
devices:                            # Device ID -> device
  table-tv: { id: table-tv, name: Table TV, kind: screen, integration: screen, player_access: true }
  ceiling: { id: ceiling, name: Ceiling light, kind: light, integration: virtual, config: { light: color } }
bindings:                           # Target -> device IDs
  table: [table-tv]
  ambient: [ceiling]
```

Screens belong to the room: GMs and admins open every screen, a paired device its own, and other users only the screen devices with `player_access: true`. A screen a player opens in the browser has to be listed under `devices` with that setting, by its device ID; the player view (`/views/players/`) opens the screen `players`.

### Touch screens

`touch` says what a paired screen's own touch screen (or mouse) may do:

| `touch`   | Allows                                                        |
| --------- | ------------------------------------------------------------- |
| `none`    | Nothing                                                       |
| `view`    | Panning, zooming, pinging, measuring and scrolling a handout, the default |
| `control` | Also dragging tokens, as `touch_user` or `touch_role`           |

```yaml
devices:
  # Moves the tokens this account controls, not while the GM has locked player movement
  player-table: { id: player-table, name: Table, kind: screen, integration: screen, touch: control, touch_user: 00000000-0000-0000-0000-000000000000 }
  # Moves every token
  gm-table: { id: gm-table, name: GM table, kind: screen, integration: screen, touch: control, touch_role: gm }
```

`control` needs exactly one of `touch_user` (an account ID) and `touch_role` (only `gm`). `touch_role: gm` only gives the right to move tokens: the screen still hides what players may not see, fog included. A room file with any other combination is invalid. The GM can lock all touch screens from the GM view. Switching scene or campaign, or resetting the scene, lifts the lock. Neither setting applies to a logged in user looking at the screen, who acts with their own rights. A changed setting reaches a screen with its next instruction; the server enforces it right away.

Paired screens are registered in the database and can be bound to targets from the app; those bindings are added to the ones in the file. See [integrations.md](./integrations.md) for each integration's `config`.

## Editing files

Scene and room files are read from disk when they are needed, nothing is watched:

- The scene list in the GM view scans the `scenes` folder, and those of the [content packs](./content-packs.md), each time it loads, so added, edited and removed scenes show up after reloading the page.
- Activating or resetting a scene reads its file, so it starts with what is in the file now. The active scene keeps what it was activated with; activate or reset it again to apply an edit.
- The room file is checked every time the room is used (activating a scene, switching variant, device statuses), so new devices and bindings apply from the next change on the table.
- A file that is invalid (syntax error, unknown version, wrong ID, ...) is skipped and the GM view lists the file with the error.

Battle map files (`*.map.json`) are read every time a screen is instructed.

## The editor

On the game master page, **New scene**, **Edit** on a scene and **Edit room** change these files from the browser. It covers entities, tokens, presets, variants, the instructions per target, and the room's devices and targets. **Preview** shows what every target would get, without instructing a device.

- Saving rewrites the file: comments are lost and fields are written in a fixed order.
- **Delete scene** removes the file and what every campaign saved of the scene during play. The scene's folder with its images and maps stays. The scene being played and scenes of content packs can't be deleted.
- A file that changed since the editor read it is not overwritten: reload the page and redo the change.
- A new scene is written as `<id>.yaml`, an existing file keeps its name and format.
- Scenes of [content packs](./content-packs.md) can be viewed and previewed, not changed.
- A file that can't be loaded has to be fixed by hand.
- The room editor changes the room file only, paired screens are managed on the devices page.
- The server needs write access to the app config dir.

## Example

[`docs/examples/battlemap`](../examples/battlemap) holds a working room and scene, which `docker compose watch` copies into the server.
