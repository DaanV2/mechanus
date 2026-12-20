# Design

## Context

Shared assets can be in nested folders. Scene files are only read from the `scenes` folder itself, and `scenes/<id>/` holds that scene's assets, so nesting scene files there would mix the two. Scene IDs only allow letters, digits, `-` and `_`.

## Decisions

- One folder per pack, instead of nesting a pack's files in each resource folder: a pack is added or removed as a whole
- The ID of a resource in a pack is based on the pack ID and the resource ID. The GM's own files keep their plain ID
- Files in a pack refer to other files of that pack without the pack ID, so a pack works whatever its folder is called
- Files are read on demand, like scene files today

## Open Questions

- How is the combined ID written? `goblin-caves:/goblin` matches `shared:/`, but a scene ID is also used as a storage key and in URLs
- Inside a pack, does `shared:/` mean the pack's shared folder or the GM's? And can a pack refer to another pack?
- Can the GM rename or delete a pack's files in the app, or is a pack read-only there?
- What is the campaign of a scene that comes from a pack?
