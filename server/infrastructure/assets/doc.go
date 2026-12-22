// Package assets resolves the asset references in scene configuration to URLs screens can load, and
// serves those assets over HTTP.
//
// Assets live in the app config folder, how they are referenced is described at [Store.Resolve].
//
// [Store] reads and serves the files, [Manager] lets the GM list, upload, rename and delete the images and
// videos among them, and adds imported battle maps.
package assets
