# Proposal

## Why

Parking lot (no milestone). Found while implementing `fix-known-small-issues`.

## What Changes

- Some browser tests fail now and then, mostly on the admin and campaign pages, when the machine is busy: in Chromium for example `tests/browser/general/admin/invites.spec.ts` "a revoked invite can't be used" and `devices.spec.ts` "a device can be bound to a target" and "a device pairs with a code, connects, and goes back to pairing when revoked", `accounts.spec.ts` "admin creates an account with roles". Firefox failed 17 of its tests with the default workers on a Windows machine (19 without the changes of `fix-known-small-issues`) and none with `--workers=2`. Compared per build on a private port, the failures happen as often without those changes
- One snapshot showed a click that did nothing, which points at input given to a prerendered page before the client has started. That would also hit a fast user. Confirm the cause first
- The token tests (`general/admin/tokens.spec.ts`, and "a player gives their character a token with an uploaded image" in `general/campaigns/characters.spec.ts`) both failed once in Desktop Firefox at `--workers=2`, run next to WebKit. The error was not captured and 12 later runs passed
- `tests/browser/general/user/login/admin.spec.ts` timed out once in Chromium waiting for the profile page after clicking "Sign in", in a run of the whole suite on a fresh server, and passed five times alone (found while extending the scene editor)
- The login, signup and master login pages only look at the access token, so they show their form to a user who only has a refresh token left

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None.

## Impact

- client pages, Playwright tests
