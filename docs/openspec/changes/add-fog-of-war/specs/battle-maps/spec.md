# Spec Delta

## ADDED Requirements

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
