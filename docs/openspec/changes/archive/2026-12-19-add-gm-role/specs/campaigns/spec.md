# Spec Delta

## MODIFIED Requirements

### Requirement: Campaign overview
The system SHALL show users the campaigns they are a member of and show GMs and admins every campaign.

#### Scenario: Player opens campaigns
- **WHEN** a user opens the campaign overview
- **THEN** only campaigns they own or play in are listed

#### Scenario: Admin opens campaigns
- **WHEN** an admin or GM opens the campaign overview
- **THEN** every campaign is listed

### Requirement: Owner and admin manage a campaign
The system SHALL let only the owner, GMs and admins edit a campaign and add or remove players, and only the owner and admins delete it; other members SHALL only see it and leave it. Campaigns without an owner SHALL be managed by GMs and admins.

#### Scenario: Member tries to edit
- **WHEN** a member who is not the owner or a GM edits the campaign
- **THEN** the system responds `PermissionDenied`

#### Scenario: GM adds a player
- **WHEN** a GM adds a player by username to a campaign they are not in
- **THEN** the player is added

#### Scenario: GM tries to delete
- **WHEN** a GM who is not the owner deletes a campaign
- **THEN** the system responds `PermissionDenied`

#### Scenario: Member leaves
- **WHEN** a member leaves a campaign
- **THEN** it no longer appears in their overview

### Requirement: Add players by username
The system SHALL add players by the username of an existing account; the campaign page SHALL link GMs to the invite flow for people without an account.

#### Scenario: Unknown username
- **WHEN** the owner adds a username that does not exist
- **THEN** the system reports that the user was not found
