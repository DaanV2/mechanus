# Proposal

## Why

Parking lot (no milestone). Found while implementing `fix-known-small-issues`.

## What Changes

- Input given to a prerendered page before the client has started is lost: a click on a button does nothing. A fast user can hit this, and it makes Playwright tests fail now and then when the machine is busy (seen in `tests/general/admin/devices.spec.ts` "a wrong code is refused", `accounts.spec.ts` and `invites.spec.ts`; also without the changes of `fix-known-small-issues`). That this is the cause is inferred from one failure snapshot, confirm it first
- The login, signup and master login pages only look at the access token, so they show their form to a user who only has a refresh token left

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None.

## Impact

- client pages, Playwright tests
