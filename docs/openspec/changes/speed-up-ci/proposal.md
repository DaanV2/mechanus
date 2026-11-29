# Proposal

## Why

Parking lot (no milestone). CI speed-ups noted in pull requests and left out of them.

## What Changes

- Playwright: more workers than the 2 CI uses, drop the `dependencies` of the mobile projects, cache the browser install (from #574)
- Docker: consider building arm64 on a native runner, which needs a step that merges both images into one manifest for the release (from #573)
- CI only, no behaviour change

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None.

## Impact

- .github/workflows/, tests/playwright.config.ts
