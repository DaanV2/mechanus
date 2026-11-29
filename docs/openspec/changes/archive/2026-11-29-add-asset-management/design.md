# Design

## Context

Assets are plain files in the app config folder: `scenes/<id>/...` and `shared/...`. `infrastructure/assets.Store` already resolves references and serves them with a content hash. This change adds writing to those folders from the browser.

## Decisions

- **No database.** The folders stay the source of truth, so hand-copied files show up in the asset browser and uploads can be used by hand-written config.
- **Upload over plain HTTP** (`POST /api/assets/upload`, the file as body), list / rename / delete over ConnectRPC (`assets/v1.AssetService`). Videos are too large to hold in an RPC message and take longer than the client's RPC timeout.
- **`assets.Manager` writes, `assets.Store` reads.** The manager confines file access with `os.Root` on one asset folder, and checks paths with the same rules on every system first: `os.Root` treats `\` as a separator on Windows.
- **Extension allow list.** Uploads are served from the origin of the web client, so only images and videos are accepted and responses carry `Content-Security-Policy: sandbox` and `nosniff`. It also keeps battle map files, which name where hidden entities are, out of reach of rename.
- **Write to a hidden temporary file, then rename**, so a screen never caches half a file under its hash.
- **Never replace a file** on upload or rename. Replacing is delete and upload.
- **The `Authorization` header only** for uploads: a browser sends the access token cookie along with requests other sites make.
- **Any logged-in user**, as for other GM actions until [`add-gm-role`](../../add-gm-role/).

## Not covered

- Warning about, or updating, scenes that use a renamed or deleted asset
- Removing folders that became empty
- Uploading battle map files (see [`add-map-import`](../../add-map-import/))
