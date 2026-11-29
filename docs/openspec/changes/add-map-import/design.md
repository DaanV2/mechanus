# Design

## Context

The Universal VTT import is built: `mechanus maps import` writes a battle map and its image into a scene's folder (see docs/configuration/battle-maps.md, "Importing maps"). Dungeondraft conversion is not.

## Decisions

- Importers convert into the battle map format; what it can't hold is left out and listed. Keeping walls and lights is the `add-map-walls-and-lights` change
- Input is judged by its content, not its file extension, and is size limited
- Existing files are never replaced

## Risks / Trade-offs

- Exported images can be large (the sample map is 4800 × 3300), which may exceed the maximum texture size of weaker TV or tablet GPUs → task 1.5
- Only one real export (format 0.3, PNG) has been tried; an image written as a `data:` URI is rejected

## Open Questions

- What does "Dungeondraft map" (task 1.2) mean? Dungeondraft already exports Universal VTT, which is covered. Its project files (`.dungeondraft_map`) are believed to reference asset packs instead of holding a rendered image (not verified), which would make converting them impractical. Decide whether 1.2 and its spec requirement stay
- Should importing require an existing scene? The spec currently says the scene doesn't have to be configured yet
- A file name that isn't a valid scene ID (for example with spaces) is rejected with a hint to use `--scene`. Slugify it instead?
- Should there be a `--force` to import a map again, instead of deleting its files first?
- Should a `.dungeondraft_map` get its own error message? Today it fails with "it has no image"
- The import is orchestrated in `cmd/maps`. Does it belong in `components`?
