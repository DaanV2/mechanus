# Spec Delta

## Purpose

Keeps the pages of signed-in users up to date with what others change, without a reload.

## ADDED Requirements

### Requirement: The GM page follows the scene
The system SHALL show changes to what the GM page tells about the scene being played on every open GM page, whoever made them, without a reload.

#### Scenario: Entity revealed
- **WHEN** one GM reveals a hidden entity while another GM has the GM page open
- **THEN** the page of the other GM shows the entity as no longer hidden

#### Scenario: Second GM
- **WHEN** one GM switches the variant or the campaign
- **THEN** the page of the other GM shows the new one

#### Scenario: GM is filling in a form
- **WHEN** the scene changes while a GM is typing on the GM page
- **THEN** what they typed stays

### Requirement: Only what happened is announced
The system SHALL NOT announce a change that was refused or failed.

#### Scenario: Unknown variant
- **WHEN** a GM switches to a variant the scene doesn't have
- **THEN** no page is told that the scene changed

### Requirement: Updates say what changed, not how
The system SHALL only tell a page which part changed, and SHALL refuse updates about a part the user may not read. The content SHALL only be sent in the answer to the read itself, with its own checks.

#### Scenario: Player asks for updates of the scene
- **WHEN** a user who is not a GM subscribes to changes of the active scene
- **THEN** the subscription is refused

#### Scenario: Hidden entry changes
- **WHEN** the GM edits a hidden journal entry while a player has the journal open
- **THEN** nothing of the entry is sent to the player

### Requirement: No changes missed
The client SHALL read its data again whenever updates start or start again, such as after a lost connection or when a hidden tab is shown.

#### Scenario: Connection drops
- **WHEN** the connection of an open page is lost, the scene changes, and the connection comes back
- **THEN** the page shows the changed scene

### Requirement: A page doesn't hold up play
The system SHALL make changes without waiting for the pages that are told about them, and SHALL bundle quick changes into a few updates that end with the final state.

#### Scenario: Slow page
- **WHEN** a page with a bad connection is open and a GM hides ten entities in quick succession
- **THEN** the screens follow as fast as without that page, and the page ends with all ten hidden

### Requirement: Updates end with access
The system SHALL stop sending updates when the token of the user expires, their session is revoked, or they may no longer read what they follow. The client SHALL continue with a refreshed token without user action when the session is still valid.

#### Scenario: Session revoked
- **WHEN** a user's session is revoked while a page is open
- **THEN** the page gets no more updates

#### Scenario: Removed from the campaign
- **WHEN** a player is removed from a campaign while following its journal
- **THEN** they get no more updates about it, and can't subscribe again

#### Scenario: Token expires
- **WHEN** the access token of an open page expires and the session is still valid
- **THEN** the page keeps following changes
