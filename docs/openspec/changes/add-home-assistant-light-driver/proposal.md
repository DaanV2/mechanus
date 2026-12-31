# Proposal

## Why

Parking lot (no milestone): moved out of M4, to be built later. Scenes can describe lighting but nothing drives real lights yet. Lights: Home Assistant is one of three separate native light integrations (Hue, Home Assistant, Matter), built on the [light providers](../../../architecture/scene-service.md#light-providers), which have the shared driver, capabilities and status.

## What Changes

- [Light provider](../../../architecture/scene-service.md#light-providers) for lights exposed by Home Assistant
- Integration config set `integrations.homeassistant` with a Home Assistant URL and access token
- Device status reported to the GM

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `device-drivers`: adds the Home Assistant light integration

## Impact

- `server/infrastructure/outputs/homeassistant`
- `components/outputs.go`
- docs/configuration/integrations/home-assistant.md, linked from docs/configuration/integrations.md
