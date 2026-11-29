# Spec Delta

## ADDED Requirements

### Requirement: Custom overlay
The system SHALL draw the client component named by a `custom` overlay on top of the view, passing it the overlay's params.

#### Scenario: Known component
- **WHEN** a screen instruction has a `custom` overlay naming a component the client has
- **THEN** the screen draws that component over the view
