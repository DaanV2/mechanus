# Proposal

## Why

What happened in a campaign (who changed the scene, which messages a prop sent) is only in the server log, which isn't
kept per campaign. Came up while adding the event API.

## What Changes

- An audit log per campaign as files on the server: who did what, and when

## Capabilities

### New Capabilities

- `audit-log`: the audit log of a campaign

### Modified Capabilities

None. `event-api` only says that the new edit events aren't sent to its clients, edited directly.

## Impact

- new listeners on the event bus, `AfterEdit` events for campaigns, characters and journals
- files in the user data folder; no database or client changes
