# Proposal

## Why

Parking lot (no milestone). Secrets a person types, such as the MQTT password or a Home Assistant token, can only be set with a flag, an environment variable or `config.yaml`, where they are plain text. Entering them in the web app is easier. Builds on [`add-secret-storage`](../add-secret-storage/proposal.md).

## What Changes

- A page in the web app to set and remove integration secrets, stored in secret storage
- A flag, environment variable or `config.yaml` value still wins over a stored one
- Stored values are never sent back to the browser

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `secret-storage`: secrets can be entered in the web app (the capability is added by `add-secret-storage`)

## Impact

- A service and handler for secrets, proto, a client page
- The integrations that read a secret setting
- docs/configuration/integrations.md
