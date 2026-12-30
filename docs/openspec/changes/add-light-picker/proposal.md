# Proposal

## Why

Parking lot (no milestone): a GM has to type a light's ID into the room device's settings by hand, and can't see which lights an integration has or what they can do. Comes after `add-light-provider-groundwork`, and is worth it once a native light driver exists.

## What Changes

- An API that lists the lights of each configured light provider with their capabilities
- The room editor offers those lights for a `light` device

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `scene-authoring`: the GM picks a light device's light from a list

## Impact

- `shared/proto/scenes/v1`, the authoring service, the room editor
