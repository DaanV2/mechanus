# Spec Delta

## ADDED Requirements

### Requirement: Philips Hue lights
The system SHALL apply a scene's light instructions (power, brightness, colour, fade, effect) to lights, rooms, zones and entertainment areas reached through Philips Hue.

#### Scenario: Scene sets a colour
- **WHEN** a scene instructs a Philips Hue light to red at 40%
- **THEN** the physical light turns red at 40% brightness

#### Scenario: Scene instructs a room
- **WHEN** a device names a Hue room or zone and a scene instructs it
- **THEN** the lights in it change together

#### Scenario: Scene instructs an entertainment area
- **WHEN** a device names a Hue entertainment area and a scene instructs it
- **THEN** each light in it does as much of the instruction as it can

#### Scenario: Integration unreachable
- **WHEN** Philips Hue cannot be reached
- **THEN** the device status shows it as unreachable and other devices are unaffected
