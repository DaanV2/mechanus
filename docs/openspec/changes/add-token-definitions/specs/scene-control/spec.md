# Spec Delta

## ADDED Requirements

### Requirement: Place a character on the map
The system SHALL let the GM place a character in the active scene during play, which adds an entity with the character's token that the character's player controls. A character SHALL be on the map at most once per scene. Linking an existing entity to a character SHALL NOT change the entity's token.

#### Scenario: Place a character
- **WHEN** the GM places a player's character on the map
- **THEN** it is drawn with the character's token, and that player can move it

#### Scenario: Character already there
- **WHEN** the GM places a character that is already placed in the scene, or that an entity is linked to
- **THEN** it is refused

#### Scenario: Placed again after removal
- **WHEN** the GM removes a placed character and places it again
- **THEN** it is on the map again

#### Scenario: Character without a token
- **WHEN** the GM places a character that has no token
- **THEN** it is drawn as a placeholder, and its player can move it

#### Scenario: Link an existing entity
- **WHEN** the GM links the `guard` entity to a character
- **THEN** the character's player can move it and it still looks like the guard
