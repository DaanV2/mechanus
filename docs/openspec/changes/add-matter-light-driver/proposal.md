# Proposal

## Why

Parking lot (no milestone): moved out of M4, to be built later. Scenes can describe lighting but nothing drives real lights yet. Lights: Matter is one of three separate native light integrations (Hue, Home Assistant, Matter), built on the [light providers](../../../architecture/scene-service.md#light-providers), which have the shared driver, capabilities and status.

## What Changes

- [Light provider](../../../architecture/scene-service.md#light-providers) for Matter lights through a native Go controller (commissioning, fabric management)
- Integration config set `integrations.matter` with fabric credentials
- Device status reported to the GM

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `device-drivers`: adds the Matter light integration

## Impact

- `server/infrastructure/outputs/matter`
- `components/outputs.go`
- docs/configuration/integrations/matter.md, linked from docs/configuration/integrations.md
