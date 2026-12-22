# battle-maps Specification

## Purpose

Defines the battle map: an authored file of grid settings and typed layers that the server reads and turns into what each screen may see, plus the live interaction on it (tokens, camera, entity visibility).

## Requirements

### Requirement: Battle map file format v0
The system SHALL read battle maps from `*.map.json` files in a scene's folder, consisting of grid settings and an ordered list of image and entity layers, where an instance group places one asset at many positions.

#### Scenario: Map with an instance group
- **WHEN** a map declares an instance group of 40 trees
- **THEN** the screen draws all 40 from one asset

### Requirement: Map selected by instruction asset
The system SHALL pick a screen's battle map from the `asset` of its screen instruction, so variants can swap maps.

#### Scenario: Variant swaps the map
- **WHEN** the `flooded` variant names `maps/cave-flooded.map.json`
- **THEN** switching to it shows the flooded map

### Requirement: Asset paths
The system SHALL resolve asset paths relative to the scene folder (`maps/cave.webp`) or from a shared folder when prefixed (`shared:/monsters/goblin.png`).

#### Scenario: Shared asset
- **WHEN** a map references `shared:/monsters/goblin.png`
- **THEN** the screen loads it from the shared assets URL

### Requirement: Map files are not served directly
The system SHALL NOT serve battle map files under `/assets/`; screens SHALL receive only the layers and entities they may see.

#### Scenario: Hidden entity
- **WHEN** a map has an entity that is hidden in the scene state
- **THEN** no screen receives that entity

### Requirement: Entity tokens
The system SHALL draw entity tokens at the position from the map file, unless the scene state holds a moved position, which takes precedence. The art and size SHALL come from the entity's token; an entity without one is drawn as a placeholder.

#### Scenario: Token moved earlier
- **WHEN** a scene is re-activated after a token was moved
- **THEN** the token is drawn at its moved position

#### Scenario: Same entity on two maps
- **WHEN** two battle maps of a scene place the `druid` entity
- **THEN** both draw it with the art and size of its token

### Requirement: Token moves, pan and zoom from screens
The system SHALL accept token moves, pans and zooms from screens over the screen WebSocket, validate them server-side, and send the result to the screens of the scene without reloading the map. Paired devices SHALL only pan and zoom.

#### Scenario: User drags a token
- **WHEN** a logged-in user moves a token they may control on a screen
- **THEN** the move is validated, stored in scene state and shown on every screen of the scene

#### Scenario: Device tries to move a token
- **WHEN** a paired device sends a token move
- **THEN** the move is rejected

### Requirement: Camera per target
The system SHALL keep the camera (pan and zoom) per target in the scene state.

#### Scenario: Camera restored
- **WHEN** a scene is re-activated
- **THEN** each target's screen opens with its last camera

### Requirement: GM entity controls
The system SHALL let the GM reveal, hide, spawn and remove entities through the scene API and the GM view, storing the change in scene state.

#### Scenario: Reveal an ambush
- **WHEN** the GM reveals a hidden goblin
- **THEN** the goblin appears on every screen of the scene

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

### Requirement: Fog of war
The system SHALL let the GM switch fog of war on and off for the active scene. Fog SHALL start off, cover the whole battle map while on until areas are revealed, be shared by the scene's variants and be stored in scene state.

#### Scenario: Fog switched on
- **WHEN** the GM switches fog on
- **THEN** every screen showing a battle map of the scene covers it

#### Scenario: Variant swaps the map
- **WHEN** areas are revealed and the scene switches to a variant with another map
- **THEN** the same areas stay revealed

### Requirement: Reveal and hide areas
The system SHALL let the GM reveal and re-hide polygon areas, both polygons drawn during play and rooms authored in the battle map file. Later areas SHALL take precedence over earlier ones.

#### Scenario: Reveal a room
- **WHEN** the GM clicks a room of the map with the reveal tool
- **THEN** it becomes visible on every screen of the scene and stays revealed after the scene is re-activated

#### Scenario: Re-hide part of a room
- **WHEN** the GM draws a hide polygon inside a revealed room
- **THEN** that part is fogged again

#### Scenario: Player tries to reveal
- **WHEN** a connection that is not a GM sends a fog change
- **THEN** it is refused

### Requirement: Fog hides tokens
The system SHALL NOT send a token whose center is fogged to connections that are not a GM, unless a player controls the entity.

#### Scenario: Goblin in fog
- **WHEN** a goblin stands in an unrevealed area
- **THEN** TV and player screens neither show nor receive it

#### Scenario: Token moves into fog
- **WHEN** the GM moves a goblin from a revealed area into fog
- **THEN** TV and player screens remove it without receiving its new position

#### Scenario: Player character in fog
- **WHEN** an entity a player controls stands in fog
- **THEN** every screen draws it above the fog

### Requirement: GM sees through fog
The system SHALL show a GM connection see-through fog, every visible token, the map's rooms and the fog tools, whatever other connections of the same screen receive.

#### Scenario: GM and TV on one screen
- **WHEN** a GM opens the screen of the table TV while fog is on
- **THEN** the GM sees the whole map and the TV only the revealed areas
