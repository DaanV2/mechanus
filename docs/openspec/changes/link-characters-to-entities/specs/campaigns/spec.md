# Spec Delta

## ADDED Requirements

### Requirement: Characters
The system SHALL let campaign members create characters in a campaign, each owned by one member. GMs SHALL be able to create a character for any member. Only the owner and GMs SHALL be able to rename or delete a character. Characters SHALL be kept when their owner leaves the campaign.

#### Scenario: Create a character
- **WHEN** a player creates a character in a campaign
- **THEN** it is listed in the campaign with that player as owner

#### Scenario: Another player's character
- **WHEN** a member who is not a GM renames or deletes another member's character
- **THEN** the request is refused

### Requirement: Characters on scene entities
The system SHALL let a GM link an entity of the active scene to a character, and unlink it, during play. The link SHALL be kept in the scene's state. It SHALL make that character's player the entity's default controller.

#### Scenario: Link an entity
- **WHEN** the GM links an entity to a character
- **THEN** the entity references the character, also after the scene is exited and loaded again

#### Scenario: Linked entity
- **WHEN** an entity references a player's character
- **THEN** that player can move the entity's token
