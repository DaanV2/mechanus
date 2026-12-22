# campaigns Specification

## Purpose

Lets users create campaigns, see the campaigns they play in, and lets the campaign owner manage its players.

## Requirements

### Requirement: Campaign overview
The system SHALL show users the campaigns they are a member of and show GMs and admins every campaign.

#### Scenario: Player opens campaigns
- **WHEN** a user opens the campaign overview
- **THEN** only campaigns they own or play in are listed

#### Scenario: Admin opens campaigns
- **WHEN** an admin or GM opens the campaign overview
- **THEN** every campaign is listed

### Requirement: Create a campaign
The system SHALL let any user create a campaign, becoming its owner.

#### Scenario: Create
- **WHEN** a user creates a campaign
- **THEN** they are recorded as its owner and see it in their overview

### Requirement: Owner and admin manage a campaign
The system SHALL let only the owner, and users with the `gm` role or a role that inherits it, edit or delete a campaign and add or remove players; other members SHALL only see it and leave it. Campaigns without an owner SHALL be managed by GMs and admins.

#### Scenario: Member tries to edit
- **WHEN** a member who is not the owner or a GM edits the campaign
- **THEN** the system responds `PermissionDenied`

#### Scenario: GM adds a player
- **WHEN** a GM adds a player by username to a campaign they are not in
- **THEN** the player is added

#### Scenario: GM tries to delete
- **WHEN** a GM who is not the owner deletes a campaign
- **THEN** it disappears from every overview

#### Scenario: Member leaves
- **WHEN** a member leaves a campaign
- **THEN** it no longer appears in their overview

### Requirement: Owner cannot be removed
The system SHALL refuse to remove the owner from their campaign's players.

#### Scenario: Remove owner
- **WHEN** an admin tries to remove the owner from the player list
- **THEN** the request is refused

### Requirement: Add players by username
The system SHALL add players by the username of an existing account; the campaign page SHALL link GMs to the invite flow for people without an account.

#### Scenario: Unknown username
- **WHEN** the owner adds a username that does not exist
- **THEN** the system reports that the user was not found

### Requirement: Soft delete
The system SHALL soft delete campaigns, keeping their player links so they can be restored from the database.

#### Scenario: Delete
- **WHEN** the owner deletes a campaign
- **THEN** it disappears from every overview while its data remains in the database

### Requirement: Characters
The system SHALL let campaign members create characters in a campaign, each owned by one member. GMs SHALL be able to create a character for any member. Only the owner and GMs SHALL be able to rename or delete a character. Characters SHALL be kept when their owner leaves the campaign.

#### Scenario: Create a character
- **WHEN** a player creates a character in a campaign
- **THEN** it is listed in the campaign with that player as owner

#### Scenario: Another player's character
- **WHEN** a member who is not a GM renames or deletes another member's character
- **THEN** the request is refused

### Requirement: Characters on scene entities
The system SHALL let a GM link an entity of the active scene to a character, and unlink it, during play. The link SHALL be kept in the scene's state. It SHALL give that character's player control of the entity.

#### Scenario: Link an entity
- **WHEN** the GM links an entity to a character
- **THEN** the entity references the character, also after the scene is exited and loaded again

#### Scenario: Linked entity
- **WHEN** an entity references a player's character
- **THEN** that player can move the entity's token

### Requirement: Distance setting
The system SHALL keep per campaign how rulers count diagonals (every diagonal one square, the default; alternating 1 and 2; or the straight line) and the size of a grid square (5 ft by default), editable by whoever may manage the campaign.

#### Scenario: Change while playing
- **WHEN** the rule of the campaign being played is changed
- **THEN** the screens count with the new rule without activating the scene again

#### Scenario: Update without the setting
- **WHEN** a campaign is updated without a distance setting
- **THEN** its distance setting stays as it was
