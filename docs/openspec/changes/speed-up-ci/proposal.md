# Proposal

## Why

Parking lot (no milestone). A ready pull request takes 9 to 13 minutes, every job runs whatever changed, and checks such as Docker and the release build do not block merging. This redesigns CI for speed and for the level of checking before merge. See `design.md`.

## What Changes

- One required check, `✅ PR gate`, that summarises every job and fails on any failed or cancelled one, ignoring skipped ones
- Jobs run only when what they check has changed; everything runs on `main` and nightly
- OpenSpec and docs site checks move into `ci.yaml` so they can block merging
- New checks: generated proto code is up to date, workflow lint
- Playwright: shards, no `dependencies` on the mobile projects, cached browser install (from #574)
- Docker: consider building arm64 on a native runner, which needs a step that merges both images into one manifest for the release (from #573)
- Release build: shorter `npm ci`, and keep the Actions cache within its limit
- CI only, no behaviour change

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None.

## Impact

- `.github/workflows/`, `tests/playwright.config.ts`, `client/playwright.config.ts`, `CLAUDE.md`
- The `main` ruleset (maintainer)
