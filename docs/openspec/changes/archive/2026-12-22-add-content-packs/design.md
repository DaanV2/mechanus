# Design

## Context

Shared assets can be in nested folders. Scene files are only read from the `scenes` folder itself, and `scenes/<id>/` holds that scene's assets, so nesting scene files there would mix the two. Scene IDs only allow letters, digits, `-` and `_`.

## Decisions

- One folder per pack, instead of nesting a pack's files in each resource folder: a pack is added or removed as a whole
- The ID of a resource in a pack is `<pack id>:<resource id>`, matching the style of `shared:/`. `:` can't occur in a plain ID, so it is never ambiguous. The GM's own files keep their plain ID. The combined ID is never used as a file name, as Windows doesn't allow `:` there
- Files in a pack refer to other files of that pack without the pack ID, so a pack works whatever its folder is called
- Inside a pack, `shared:/x` is the pack's `shared/x`, or the GM's `shared/x` when the pack has no such file. Packs can't refer to each other. The GM's own files can use a pack with `<pack id>:shared:/x`
- The assets of a pack can be uploaded, renamed and deleted in the app like the GM's own; updating a pack replaces those changes. Packs themselves are only added and removed on disk
- A scene of a pack has no campaign, as a pack can't know the campaigns of a table
- A pack comes from someone else, so links inside it are not followed
- Files are read on demand, like scene files today
