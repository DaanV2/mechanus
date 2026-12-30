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

### Requirement: List own characters
The system SHALL let a user without the `gm` role list their own characters, over all campaigns or of one. The list SHALL only hold characters the caller plays, and SHALL leave out those of a deleted campaign or of a campaign the caller may not see.

#### Scenario: Player lists their characters
- **WHEN** a player lists their own characters
- **THEN** their characters are returned, and no character of another user

#### Scenario: GM lists their own characters
- **WHEN** a GM lists their own characters
- **THEN** characters of other users are not returned

#### Scenario: Left campaign
- **WHEN** a player who is not a GM has left a campaign and lists their own characters
- **THEN** their characters of that campaign are not returned, until they are added again

### Requirement: Characters page
The client SHALL provide a page, usable on a phone, listing the characters of the logged in user with the campaign each belongs to, over all campaigns the user may see. It SHALL NOT list characters of other users, also not for GMs, nor characters of a deleted campaign or of a campaign the user may no longer see. Selecting a character SHALL open its edit page.

#### Scenario: Characters in two campaigns
- **WHEN** a player with a character in each of two campaigns opens the Characters page
- **THEN** both are listed with their campaign

#### Scenario: GM opens the page
- **WHEN** a GM opens the Characters page
- **THEN** only the GM's own characters are listed

#### Scenario: Player left a campaign
- **WHEN** a player who is not a GM leaves a campaign and opens the Characters page
- **THEN** their characters of that campaign are not listed

#### Scenario: Player is added again
- **WHEN** that player is added to the campaign again
- **THEN** their characters of that campaign are listed again

### Requirement: Character edit page
The client SHALL provide a page per character on which whoever may manage the character can rename it, edit its token and the token's images, and delete it. The page SHALL link to the character's journal. A campaign's list of characters SHALL link each character the user may manage to this page.

#### Scenario: Rename a character
- **WHEN** a player renames their character on its edit page
- **THEN** the new name is shown there, on the Characters page and in the campaign

#### Scenario: Delete a character
- **WHEN** a player deletes their character on its edit page
- **THEN** they return to the Characters page and it is no longer listed

#### Scenario: From the campaign page
- **WHEN** a GM selects a player's character in the campaign's list
- **THEN** its edit page opens

#### Scenario: Open the journal
- **WHEN** a player selects the journal button on the edit page
- **THEN** the journal of that character opens

#### Scenario: Another member's edit page
- **WHEN** a member who is not a GM opens the edit page of another member's character
- **THEN** no controls to change it are offered

### Requirement: Read a character
The system SHALL let GMs and the members of a campaign read a single character of it, and SHALL answer not found to everyone else.

#### Scenario: Member reads another's character
- **WHEN** a member reads another member's character
- **THEN** it is returned, marked as not manageable by them

#### Scenario: Outsider
- **WHEN** a user who is not a GM asks for a character of a campaign they are not in
- **THEN** the system answers not found
