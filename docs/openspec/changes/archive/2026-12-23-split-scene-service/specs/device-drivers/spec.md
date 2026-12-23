# Spec Delta

## ADDED Requirements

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
