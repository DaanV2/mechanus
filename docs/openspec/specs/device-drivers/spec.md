# device-drivers Specification

## Purpose

Defines how scene instructions reach non-screen devices through integration drivers, how the GM sees whether devices are reachable, and the MQTT integration for custom devices.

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
