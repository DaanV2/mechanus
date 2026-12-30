## Why

Dependabot has open alerts on `main` that `govulncheck` doesn't report, so the server checks don't catch them.
`just server fix`, the first step of `just server checks`, also rewrites two files that were never committed.

## What Changes

- npm (`client/`, `docs/site/`): update `cross-spawn` (critical and high), `@sveltejs/kit` (high), `@sveltejs/adapter-static`,
  `minimatch`, `cookie` and `postcss-selector-parser` to patched versions.
- `server/go.mod`: update `github.com/go-chi/chi/v5` to 5.3.0 or later. It is indirect, through the `buf` tool.
- `github.com/docker/docker` (medium, also through `buf`) has no patched version under that module path:
  wait for `buf` to move off it, or dismiss the alert.
- Commit the `go fix` rewrites of embedded struct literals in `server/infrastructure/transport/http/servers/config.go`
  and `server/tests/component/infrastructure/authentication/jwt_service_test.go`.

## Outcome

The Go alerts, the `@sveltejs/*` and `cookie` alerts and the `go fix` rewrites were already resolved on `main`.
This change updated the rest:

- `client/`: `cross-spawn` and `minimatch`, plus `typescript-eslint` (it pulled in an old `minimatch`) and `semver` (flagged by `npm audit`).
- `docs/site/`: `minimatch` and `postcss-selector-parser`. `package.json` has an `overrides` entry for the latter, because
  `@tailwindcss/typography` 0.5.20, the latest, pins it to 6.0.10. Remove the override once it allows a patched version.

## Impact

Dependencies and code style only, no behaviour changes.
