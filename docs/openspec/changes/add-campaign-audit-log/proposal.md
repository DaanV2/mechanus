# Proposal

## Why

What happened in a campaign (who changed the scene, which messages a prop sent) is only in the server log, which a GM
can't read in the app and which isn't kept per campaign. Came up while adding the event API.

## What Changes

- An audit log per campaign: who did what, and when
- A page where a GM reads it

## Capabilities

### New Capabilities

- `audit-log`: the audit log of a campaign

### Modified Capabilities

None.

## Impact

- new model and repository, listeners on the event bus, a page in the client
