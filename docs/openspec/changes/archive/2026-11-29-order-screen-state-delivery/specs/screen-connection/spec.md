# Spec Delta

## ADDED Requirements

### Requirement: Ordered delivery per connection
The system SHALL deliver screen messages to each connection in the order they were produced, including initial setup replies.

#### Scenario: Two quick variant switches
- **WHEN** the GM switches variant twice in quick succession
- **THEN** every screen ends on the state of the second switch

### Requirement: Connections that miss messages are closed
The system SHALL close a screen connection that is too far behind or that a message could not be written to, rather than skip messages, and SHALL NOT delay other connections or the change being delivered while a client is slow.

#### Scenario: Screen stops reading
- **WHEN** a screen stops reading while changes keep being made
- **THEN** its connection is closed, and it gets the current state after reconnecting
