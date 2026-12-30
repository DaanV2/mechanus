# Spec Delta

## ADDED Requirements

### Requirement: Pick a light
The system SHALL let the GM choose the light of a `light` device from the lights its integration has, showing what each can do.

#### Scenario: Adding a light
- **WHEN** the GM adds a light device to the room for a configured light integration
- **THEN** that integration's lights are offered by name, with their capabilities

#### Scenario: Default integration
- **WHEN** the GM adds a light device to the room
- **THEN** its integration defaults to one that drives lights
