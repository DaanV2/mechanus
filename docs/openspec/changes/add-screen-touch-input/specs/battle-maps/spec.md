# Spec Delta

## ADDED Requirements

### Requirement: Touch modes
The system SHALL apply a per-device `touch` setting: `none` ignores touch, `view` (the default) allows pan, zoom, ping and measure, and `control` also moves tokens as the configured user or as the GM. The setting SHALL NOT change what the screen is shown.

#### Scenario: View mode
- **WHEN** a player drags a token on a `view` mode table screen
- **THEN** the token does not move

#### Scenario: Control mode
- **WHEN** a table screen is in `control` mode as a player
- **THEN** tokens that player controls can be moved by touch

#### Scenario: Control mode as GM
- **WHEN** a table screen is in `control` mode as `gm`
- **THEN** every token can be moved by touch, and fogged tokens stay hidden on it

### Requirement: Touch lock
The system SHALL let the GM disable touch input on screens live, for the active scene.

#### Scenario: Lock touch
- **WHEN** the GM locks touch
- **THEN** touch input on screens is ignored until unlocked or another scene is activated

## MODIFIED Requirements

### Requirement: Token moves, pan and zoom from screens
The system SHALL accept token moves, pans and zooms from screens over the screen WebSocket, validate them server-side, and send the result to the screens of the scene without reloading the map. Paired devices SHALL be limited by their touch mode and the touch lock.

#### Scenario: User drags a token
- **WHEN** a logged-in user moves a token they may control on a screen
- **THEN** the move is validated, stored in scene state and shown on every screen of the scene

#### Scenario: Device tries to move a token
- **WHEN** a paired device that is not in `control` mode sends a token move
- **THEN** the move is rejected
