# Proposal

## Why

Parking lot (no milestone). The GM view polls device statuses every 10 seconds, so a dropped device takes that long to show (from #561).

## What Changes

- The server pushes device status changes to the GM view, replacing the polling
- The statuses shown stay the same

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None.

## Impact

- `DeviceMonitor`, `scenes/v1`, GM view, docs/architecture/scenes.md, docs/architecture/scene-service.md
