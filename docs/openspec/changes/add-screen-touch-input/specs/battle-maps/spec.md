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

#### Scenario: Scene switch lifts the lock
- **WHEN** the GM switches scene or campaign while touch is locked, and later switches back
- **THEN** touch screens are not locked

#### Scenario: Lock touch
- **WHEN** the GM locks touch
- **THEN** touch input on screens is ignored until unlocked or another scene is activated

### Requirement: Pings
The system SHALL let logged-in users and paired touch screens ping a spot of the battle map, by holding a pointer still or with a ping tool, and SHALL show the ping with the sender's name on every screen showing that battle map. The name SHALL be set by the server. Pings SHALL NOT be stored.

#### Scenario: Ping from a phone
- **WHEN** a player long presses the map on their own device
- **THEN** the table screen showing that map shows a ping with the player's name

#### Scenario: Another map
- **WHEN** a screen of the same scene shows a different battle map
- **THEN** it does not show the ping

#### Scenario: Touch off
- **WHEN** a paired screen with touch `none`, or locked, sends a ping or a ruler
- **THEN** it is rejected

### Requirement: Ruler
The system SHALL offer a ruler that measures between grid squares in squares and feet, counted as the campaign's distance setting says. A ruler SHALL be private unless its owner chooses to show others, and a shown ruler SHALL appear on every screen showing that battle map until it is let go or stops being sent.

#### Scenario: Private ruler
- **WHEN** a player measures without "show others"
- **THEN** nothing is sent to other screens

#### Scenario: Shared ruler
- **WHEN** a player measures with "show others"
- **THEN** the other screens showing that map show the line, the name and the distance until the player lets go

### Requirement: Own view on a user's device
The system SHALL let a logged-in user pan and zoom on their own device without changing the camera of the target, following that camera until they do, and SHALL let them go back to following. A GM SHALL be able to switch to moving the camera of the target from their own device, off by default. Another map SHALL put a device back to following.

#### Scenario: Player looks around
- **WHEN** a player pans on their phone
- **THEN** nothing is sent and the table does not move

#### Scenario: GM frames the table
- **WHEN** a GM turns on moving the table and pans
- **THEN** the table and the screens following it move

#### Scenario: Player moves the camera anyway
- **WHEN** a user who is not a GM sends a camera change
- **THEN** it is rejected

## MODIFIED Requirements

### Requirement: Token moves, pan and zoom from screens
The system SHALL accept token moves, pans and zooms from screens over the screen WebSocket, validate them server-side, and send the result to the screens of the scene without reloading the map. Of the logged-in users only GMs SHALL move the camera of a target. Paired devices SHALL be limited by their touch mode and the touch lock.

#### Scenario: User drags a token
- **WHEN** a logged-in user moves a token they may control on a screen
- **THEN** the move is validated, stored in scene state and shown on every screen of the scene

#### Scenario: Device tries to move a token
- **WHEN** a paired device that is not in `control` mode sends a token move
- **THEN** the move is rejected
