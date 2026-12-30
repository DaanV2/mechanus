# Spec Delta

## ADDED Requirements

### Requirement: Light devices
The system SHALL apply a scene's light instruction to the light that a room device of kind `light` names in its `light` setting, among the lights of its integration.

#### Scenario: Scene sets a colour
- **WHEN** a scene instructs a colour light to `#ff0000` at 40%
- **THEN** that light is told to turn on red at 40% brightness

#### Scenario: Turned off
- **WHEN** a light instruction is off, or has a brightness of 0
- **THEN** the light is turned off

#### Scenario: No colour given
- **WHEN** a light instruction that is on has no colour
- **THEN** the light keeps the colour it has

#### Scenario: Unknown light
- **WHEN** a light device names no light, or one its integration does not have
- **THEN** the instruction fails for that device only, and its status shows it as offline with the reason

### Requirement: Instructions are fitted to what a light can do
Each light SHALL have a list of capabilities (brightness, colour, colour temperature, fade, effects). The system SHALL send a light only what it supports and SHALL NOT report the rest as a failure.

#### Scenario: Colour for a white light
- **WHEN** a scene sets a colour and brightness on a light without the colour capability
- **THEN** the light gets the brightness and no error is reported

#### Scenario: Colour on a white light with a temperature
- **WHEN** a scene sets a warm orange on a light with colour temperature but no colour
- **THEN** the light gets a warm white

#### Scenario: Plain switch
- **WHEN** a scene dims a light without the brightness capability to 30%
- **THEN** the light is turned on

#### Scenario: Effect ends
- **WHEN** an instruction without an effect follows one with an effect
- **THEN** the light stops the effect

#### Scenario: Unknown effect
- **WHEN** a scene asks for an effect the light does not have
- **THEN** the rest of the instruction is applied without the effect

### Requirement: Light status
The system SHALL report a light device as `online` when its integration can be reached and reports the light as reachable, and otherwise as `offline` with the reason.

#### Scenario: Bulb without power
- **WHEN** the integration reports the light as unreachable
- **THEN** the GM's Devices table shows the device as `offline`

### Requirement: Virtual lights
The system SHALL offer a virtual light integration, off unless `integrations.virtual.lights` is enabled, with the lights `color` (all capabilities), `white` (brightness, colour temperature, fade), `dimmable` (brightness, fade) and `switch` (none), and SHALL log what each is told.

#### Scenario: Trying a scene without hardware
- **WHEN** virtual lights are enabled and a scene instructs a device with integration `virtual` and light `color`
- **THEN** the action is logged and the device is `online`

#### Scenario: Disabled
- **WHEN** virtual lights are not enabled and the room has a `virtual` device
- **THEN** the device is `offline` as its integration is not configured
