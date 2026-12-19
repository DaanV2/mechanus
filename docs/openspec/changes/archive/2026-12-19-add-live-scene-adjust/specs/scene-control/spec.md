# Spec Delta

## ADDED Requirements

### Requirement: Live adjustments
The system SHALL let any logged-in user change an instructed light target (on / off, brightness, colour) or music target (play / pause, volume) of the active scene during play, keeping every other field of the instruction, and SHALL store the result as a scene state override until it is dropped, the variant is switched or the scene is reset.

#### Scenario: Dim the lights
- **WHEN** the GM lowers the brightness of the `ceiling` target
- **THEN** only the devices of that target are instructed, and the adjustment is still there when the scene is activated again after another one

#### Scenario: Variant switch
- **WHEN** the GM switches to another variant
- **THEN** the adjustments are dropped

#### Scenario: Choosing the active variant
- **WHEN** the GM chooses the variant that is already active
- **THEN** the adjustments are kept

#### Scenario: Unknown target
- **WHEN** a light or music target without an instruction is adjusted
- **THEN** the request is refused and nothing changes

### Requirement: Custom presets
The system SHALL let any logged-in user activate a preset of the active scene, making its payload the instruction of its custom target.

#### Scenario: Fog burst
- **WHEN** the GM presses the `Fog burst` preset
- **THEN** the devices of its target receive the payload and the preset is shown as active

### Requirement: Drop an adjustment
The system SHALL let any logged-in user drop the adjustment of one target.

#### Scenario: Back to the scene's setting
- **WHEN** the GM drops the adjustment of the `ceiling` light
- **THEN** the light gets the active variant's instruction again and other adjustments stay
