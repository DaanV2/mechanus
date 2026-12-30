# device-drivers Specification

## Purpose

Defines how scene instructions reach non-screen devices through integration drivers, how light devices are driven, how the GM sees whether devices are reachable, and the MQTT integration for custom devices.

## Requirements

### Requirement: Devices are instructed concurrently with a timeout
The system SHALL instruct all devices of a scene concurrently and SHALL abandon an instruction that exceeds its per-instruction timeout without blocking the others.

#### Scenario: One slow device
- **WHEN** one light bridge does not answer while a scene activates
- **THEN** the other devices are instructed on time and the slow one is reported as failed

### Requirement: Integration configuration
The system SHALL read global integration settings (credentials, bridge or broker addresses) from a config set per integration, and device-specific settings from the device's room configuration.

#### Scenario: Broker address
- **WHEN** `integrations.mqtt` sets a broker address
- **THEN** the MQTT driver connects to that broker

### Requirement: Device status for the GM
The system SHALL track a health / connection status per device and let the GM list it; screens SHALL be `online` while the device has its screen open.

#### Scenario: TV closes its screen
- **WHEN** a bound TV closes the device view
- **THEN** its status in the GM view's Devices table is no longer `online`

### Requirement: MQTT custom devices
The system SHALL publish a scene's opaque payload for an MQTT device, retained, to the device's configured topic (default `mechanus/devices/<device-id>/set`), wrapped as `{scene, variant, target, payload}`.

#### Scenario: Scene activates with an MQTT device
- **WHEN** a scene instructs a target bound to MQTT device `fog-machine`
- **THEN** a retained message is published to `mechanus/devices/fog-machine/set` with the scene, variant, target and payload

### Requirement: MQTT scene events and availability
The system SHALL publish scene events to `mechanus/events/scene` (not retained) and its availability to `mechanus/status` as `online` / `offline` (retained, with `offline` as last will).

#### Scenario: Server goes away
- **WHEN** the server disconnects from the broker unexpectedly
- **THEN** `mechanus/status` reads `offline`

### Requirement: A slow device only holds up itself
The system SHALL carry out changes that don't involve a device without waiting for an instruction that device is still handling.

#### Scenario: Moving a token while a light is slow
- **WHEN** a scene was activated, its light bridge has not answered yet, and the GM moves a token
- **THEN** the screens show the token at its new place before the light bridge answers or times out

#### Scenario: Editing the journal while a light is slow
- **WHEN** a light bridge has not answered yet and the GM saves a journal entry
- **THEN** the entry is saved and the info boards show it without waiting for the light bridge

### Requirement: Instructions reach a device in order
The system SHALL send each device its instructions and live battle map changes one at a time, in the order the changes were made.

#### Scenario: Two quick variant switches
- **WHEN** the GM switches to variant `night` and then to `day` while a device still handles the instruction of `night`
- **THEN** the device gets the instruction of `day` after it, and ends up showing `day`

#### Scenario: The request that made a change ends early
- **WHEN** the browser that switched the variant disconnects while the instruction waits for a slow device
- **THEN** the device still gets the instruction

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
