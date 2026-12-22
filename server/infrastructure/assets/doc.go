// Package assets resolves the asset references in scene configuration to URLs screens can load, and
// serves those assets over HTTP.
//
// Assets live in the app config folder:
//   - scene assets in the scene's own folder, <app config dir>/scenes/<scene id>/..., referenced by a
//     path relative to that folder (maps/cave.webp);
//   - shared assets in <app config dir>/shared/..., referenced with the shared:/ prefix
//     (shared:/monsters/goblins/goblin.png).
//
// A content pack has both below <app config dir>/packs/<pack id>/. In the configuration of a pack's scene, shared:/
// means the pack's shared folder, or the GM's when the pack doesn't have the file. The GM's own configuration can use
// a pack's shared assets with <pack id>:shared:/.
//
// Resolved URLs carry a content hash (?v=<hash>), so screens can cache them for as long as the file
// does not change.
//
// [Store] reads and serves the files, [Manager] lets the GM list, upload, rename and delete the images and
// videos among them, and adds imported battle maps.
package assets
