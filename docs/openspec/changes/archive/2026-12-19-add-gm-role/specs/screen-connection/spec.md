# Spec Delta

## MODIFIED Requirements

### Requirement: Screen access check
The system SHALL let GMs open every screen, a paired device only its own screen, and other users only the screen devices the room configuration marks with `player_access`, answering `403` when access is denied after the route policy passed.

#### Scenario: Device opens another screen
- **WHEN** a paired device requests the screen of a different device ID
- **THEN** the system responds `403`

#### Scenario: Player opens the GM's screen
- **WHEN** a player requests a screen the room does not mark as open to players
- **THEN** the system responds `403`

#### Scenario: Player opens the table screen
- **WHEN** a player requests a screen the room marks as open to players
- **THEN** the screen connects
