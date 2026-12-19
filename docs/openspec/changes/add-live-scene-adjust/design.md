# Design

## Context

The domain already layers `State.Overrides` over the configured instructions (`Scene.Adjust`), and `SceneService.Adjust` existed without an API. An override replaces the whole instruction of a target.

## Decisions

Settled with the user on 2026-12-19.

- **Lights** can change on / off, brightness and colour; **music** play / pause and volume.
- **Partial changes.** A request carries only the changed fields. The server lays them over the target's effective instruction while holding the scene lock, so two quick changes don't overwrite each other.
- **Only instructed targets** can be adjusted: a light or music target without an instruction has nothing to lay a change over, and dropping such an override would release the target.
- **Custom devices** get named presets defined in the scene file, not a payload editor. Clients send a preset ID, never a payload.
- **A preset stays set**: it is the target's current instruction until another preset, a drop, a variant switch or a reset. No one-shot presets.
- **A variant switch drops adjustments.** Choosing the variant that is already active is no switch and keeps them.
- **One target can be dropped** (`ClearAdjustment`), falling back to the variant's instruction.
- **Scene file version stays 1**: `presets` is optional.

## Limitations

- An override is a copy of the whole instruction, so later edits to the scene file's other fields of that target don't show until the override is dropped.
- Drivers receive the whole instruction again after a change. A music driver must not restart its playlist when only the volume changed (for `add-spotify-music-driver` and `add-apple-music-driver`).
- Adjustments are saved with the rest of the scene state, on load and exit, so they are lost when the server is killed.
