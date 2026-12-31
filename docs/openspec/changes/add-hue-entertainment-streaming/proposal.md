# Proposal

## Why

Parking lot (no milestone). The Philips Hue integration treats an entertainment area as its set of lights, told one by one at about 10 commands per second. Fast changes across an area, such as lightning or flickering fire over several lamps, need Hue's entertainment streaming.

## What Changes

- Stream colours to a Hue entertainment area over its DTLS protocol (needs the client key from pairing, which openhue-go does not implement)
- Something that produces the fast changes: scenes have no instruction that would today

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `device-drivers`: streaming to Philips Hue entertainment areas

## Impact

- `server/infrastructure/outputs/hue`
- Light instructions in `engine/scenes`
