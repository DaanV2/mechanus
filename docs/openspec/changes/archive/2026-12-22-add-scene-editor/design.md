# Design

## Decisions

- **Separate `AuthoringService`** in `scenes/v1` with its own messages (`SceneConfig`, `RoomConfig`, ...). The `SceneService` messages describe the running scene, not the files.
- **The whole file goes over the wire**, fields the editor has no control for included (presets, params, effects, fades, tags), so saving a hand-written file keeps them.
- **Revisions**: reading returns a hash of the file; saving requires it (empty creates a new file). A file edited by hand in the meantime is not overwritten.
- **Writing**: the existing file keeps its name and format, new files are `.yaml`; written to a temporary file and renamed. Comments are lost, fields are written in a fixed order.
- **Validation on save only** (`scenes.Config.Validate`, `devices.Room.Validate`). The loader is not stricter than before.
- **Pack scenes are read-only**: a pack update would overwrite the edit.
- **The room editor edits the room file**, not the merged room, so paired devices are not written into it.
- **Preview** resolves the draft in the editor like a first activation (`scenes.Load(cfg, nil)`): screens are built by the screen driver and drawn with the screen renderer, the other targets are listed. Nothing is sent to a driver and no state is read or written.
