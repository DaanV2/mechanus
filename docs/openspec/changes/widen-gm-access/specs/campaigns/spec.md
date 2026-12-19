# Spec Delta

## MODIFIED Requirements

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
