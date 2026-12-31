# Proposal

## Why

Parking lot (no milestone): moved out of M4. Scenes can describe lighting but nothing drives real lights yet. Lights: Philips Hue is one of three separate native light integrations (Hue, Home Assistant, Matter), built on the [light providers](../../../architecture/scene-service.md#light-providers), which have the shared driver, capabilities and status.

## What Changes

- [Light provider](../../../architecture/scene-service.md#light-providers) for lights through a Philips Hue bridge, on the API client of [openhue-go](https://github.com/openhue/openhue-go)
- A device can name a light, a room, a zone or an entertainment area
- Integration config set `integrations.hue` with a Hue bridge address and app key
- Device status reported to the GM

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `device-drivers`: adds the Philips Hue light integration

## Impact

- `server/infrastructure/outputs/hue`
- `components/outputs.go`
- docs/configuration/integrations.md
