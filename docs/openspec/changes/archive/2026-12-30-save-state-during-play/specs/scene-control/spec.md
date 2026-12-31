# Spec Delta

## ADDED Requirements

### Requirement: State survives an unclean stop
The system SHALL save the state of the active scene while it is played, so that a server that stops without shutting down loses at most the last few seconds of changes.

#### Scenario: Power cut during play
- **WHEN** a token was moved a minute before the server loses power
- **THEN** after starting again the token is where it was moved to
