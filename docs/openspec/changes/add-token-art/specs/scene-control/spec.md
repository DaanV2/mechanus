# Spec Delta

## ADDED Requirements

### Requirement: Change token art
The system SHALL let the GM change which art an entity's token has during play, keeping the choice as scene state.

#### Scenario: A druid changes shape
- **WHEN** the GM gives the `druid` entity the bear art
- **THEN** battle map screens draw the bear where the druid stands, and the scene's files are unchanged
