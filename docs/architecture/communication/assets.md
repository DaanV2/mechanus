# Scene assets

## References

<!-- go-document-it: generated from server/infrastructure/assets/assets.go (Store.Resolve); edit the Go comment instead of this section -->

Resolve turns an asset reference from the configuration of the given scene into a URL a screen can load.

  - A path relative to the scene's folder, `maps/cave.webp`, is a scene asset, in
    `<app config dir>/scenes/<scene id>/`.
  - `shared:/monsters/goblins/goblin.png` is a shared asset, in `<app config dir>/shared/`.
  - Absolute http(s) URLs are passed through untouched.

A content pack has both folders below `<app config dir>/packs/<pack id>/`. In the configuration of a
pack's scene, `shared:/` means the pack's shared folder, or the GM's when the pack doesn't have the file.
The GM's own configuration can use a pack's shared assets with `<pack id>:shared:/`.

Resolved URLs carry a content hash (`?v=<hash>`), so screens can cache them for as long as the file
does not change.

## Serving

Scene assets (maps, images, video) are served by `infrastructure/assets.Store` under `/assets/`. The screen driver resolves [references](#references) to URLs; versioned requests (`?v=<hash>`) are served `Cache-Control: immutable`. Only files inside a scene folder or the shared folder are served, never scene configs (`scenes/<id>.yaml`), battle map files (`*.map.json`, which the server reads itself) or other config files. Responses carry the media type of the extension, `Content-Security-Policy: sandbox` and `X-Content-Type-Options: nosniff`, as uploaded files share the origin of the web client.

## Managing files

`infrastructure/assets.Manager` changes the files: it lists, saves, renames and deletes the images and videos in one scene folder, the shared folder or the shared folder of a [content pack](../../configuration/content-packs.md), confined to that folder. A pack's scene is named by its ID, `<pack>:<scene>`; a pack's shared folder by the `pack` field with an empty scene ID. `AssetService` exposes listing, renaming and deleting. Uploading is `POST /api/assets/upload?scene_id=<id, empty for shared>&pack=<id, only for a pack's shared assets>&path=<path>` with the file as body (`transport/http.AssetUploadHandler`), so large videos are streamed to disk. It needs a user access token in the `Authorization` header, cookies are ignored. Scene and shared folders need a GM. A player uploads with `?character_id=<id>&path=<file name>` instead: images only, into `shared/characters/<owner id>/<character id>/`, for their own characters. The answer is `201` with an `UploadAssetResponse` as proto JSON, or a plain text error: `400` invalid path or empty file, `401` / `403` not allowed, `404` unknown scene or pack, `409` name in use, `413` over `assets.max-upload-size-mb`, `415` not an image or video.

