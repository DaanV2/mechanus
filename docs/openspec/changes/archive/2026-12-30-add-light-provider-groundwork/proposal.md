# Proposal

## Why

Parking lot (groundwork for the native light drivers). Scenes can describe lighting, but there is no shared notion of a light: which lights an integration has, what each can do, and how a scene instruction turns into something a particular light can carry out. Without it the Hue, Home Assistant and Matter changes would each invent their own.

## What Changes

- A **light provider** interface: the integration lists its lights and carries out an action on one of them
- A **light** has an ID, a name, whether it can be reached, and a list of **capabilities** (brightness, colour, colour temperature, fade, effects)
- One shared driver on top of the existing driver framework: it finds the light a room device names, fits the scene's instruction to the light's capabilities, and reports the device status
- A **virtual light integration**, off by default, with a few pretend lights that log what they are told
- No Hue, Home Assistant or Matter code; those stay in their own changes, which now build a light provider

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `device-drivers`: how light devices are driven, what happens with what a light can't do, their status, and the virtual lights

## Impact

- `server/engine/lights`, `server/application/services/lights`, `server/infrastructure/outputs/virtual`
- `server/components/outputs.go`, `server/cmd/server.go`, `server/engine/devices/kind.go`
- docs/architecture/scenes.md, scene-service.md, docs/configuration/integrations.md
- No proto or client changes
