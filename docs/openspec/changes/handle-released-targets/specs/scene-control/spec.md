# Spec Delta

## ADDED Requirements

### Requirement: Released targets
When a scene activation, a variant switch, a campaign switch or dropping an adjustment leaves a previously instructed target without an instruction, the system SHALL apply the released-target behaviour of each device bound to it: `reset`, `stop` or `keep`. Without a setting on the device in the room file, a screen SHALL reset to blank, a music device SHALL stop, and lights and custom devices SHALL keep their last instruction.

#### Scenario: Music not in the new scene
- **WHEN** the new scene has no music instruction
- **THEN** the music stops

#### Scenario: Screen not in the new scene
- **WHEN** the new scene has no instruction for a screen the previous scene used
- **THEN** that screen goes blank

#### Scenario: Light not in the new scene
- **WHEN** the new scene has no instruction for a light the previous scene used
- **THEN** the light stays as it was

#### Scenario: Device with its own setting
- **WHEN** a music device is set to `keep` in the room file and the new scene has no music instruction
- **THEN** the music plays on

#### Scenario: Campaign without a scene
- **WHEN** the GM switches to a campaign that has no active scene
- **THEN** every target of the previous campaign's scene is released
