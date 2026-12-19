# Spec Delta

## ADDED Requirements

### Requirement: Token control
The system SHALL only accept a token move from a screen when its user is listed in the entity's `controlled_by` or is a GM. Linking an entity to a character SHALL add the character's player to `controlled_by`.

#### Scenario: Player moves own token
- **WHEN** a player moves their character's token
- **THEN** the move is accepted

#### Scenario: Player moves a goblin
- **WHEN** a player moves an entity they do not control
- **THEN** the move is rejected and the token goes back on their screen

### Requirement: GM assigns control
The system SHALL let the GM add or remove any account from an entity's `controlled_by`, including the player of the linked character. It SHALL be kept in the scene's state.

#### Scenario: Share a summon
- **WHEN** the GM adds two players to a summoned creature
- **THEN** both can move it

### Requirement: Movement lock
The system SHALL let the GM freeze and unfreeze all player token movement during play.

#### Scenario: Freeze
- **WHEN** the GM locks movement
- **THEN** player token moves are rejected until unlocked, while the GM can still move tokens

## MODIFIED Requirements

### Requirement: Token moves, pan and zoom from screens
The system SHALL accept token moves, pans and zooms from screens over the screen WebSocket, validate them server-side, and send the result to the screens of the scene without reloading the map. Paired devices SHALL only pan and zoom.

#### Scenario: User drags a token
- **WHEN** a logged-in user moves a token they may control on a screen
- **THEN** the move is validated, stored in scene state and shown on every screen of the scene

#### Scenario: Device tries to move a token
- **WHEN** a paired device sends a token move
- **THEN** the move is rejected
