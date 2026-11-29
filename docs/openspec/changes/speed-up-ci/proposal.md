# Proposal

## Why

Parking lot (no milestone). CI speed-ups noted in pull requests and left out of them.

## What Changes

- Playwright: more workers than the 2 CI uses, drop the `dependencies` of the mobile projects, cache the browser install (from #574)
- Docker: consider building arm64 on a native runner, which needs a step that merges both images into one manifest for the release (from #573)
- Release build check: its own Go cache for the cross-compiled targets. Compiling them from nothing took 4m45s of a 6m15s job, as the cache shared with the server checks holds nothing they can reuse. Left over: `npm ci` in the GoReleaser hook (45s), whether the release assets job should use the cache too, and the repository's cache space (10.4 of 10 GB in use on 2026-11-29, before this cache of about 1 GB)
- CI only, no behaviour change

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None.

## Impact

- .github/workflows/, tests/playwright.config.ts
