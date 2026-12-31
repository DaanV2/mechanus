# Proposal

## Why

Parking lot (no milestone). The Philips Hue bridge and the MQTT broker can only be set with a flag, an environment variable or `config.yaml`, where their secrets are plain text, and getting a Hue application key means sending a request by hand. An integrations page in the web app does both. Builds on [`add-secret-storage`](../add-secret-storage/proposal.md).

## What Changes

- An integrations page for operators and admins, to set up and remove Philips Hue and MQTT
- Philips Hue can be set up by typing the bridge address and application key, or with a guided setup: find the bridge, press its button, and the server gets and saves the key
- What is saved is kept in secret storage and applies without a restart
- Flags, environment variables and `config.yaml` still win over what is saved
- Stored secrets are never sent back to the browser

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `secret-storage`: secrets can be entered in the web app (the capability is added by `add-secret-storage`)
- `device-drivers`: integrations can be set up in the web app, Philips Hue with a guided setup

## Impact

- `application/services/integrations`, `infrastructure/outputs/connections`, proto `integrations/v1`, a client page
- Hue bridge discovery and pairing in `infrastructure/outputs/hue`
- docs/configuration/integrations
