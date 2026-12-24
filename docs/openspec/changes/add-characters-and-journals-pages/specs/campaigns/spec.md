# Spec Delta

## ADDED Requirements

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
