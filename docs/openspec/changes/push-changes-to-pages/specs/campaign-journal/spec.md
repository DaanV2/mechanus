# Spec Delta

## MODIFIED Requirements

### Requirement: Journal page
The client SHALL provide a journal page per campaign, usable on a phone, that lists the entries the user may see with their notes, lets members write notes, and lets GMs edit entries. An open page SHALL follow what others change without a reload, and SHALL take away what the user may no longer see.

#### Scenario: Player takes a note
- **WHEN** a player opens the journal of their campaign and adds a note to an entry
- **THEN** the note is listed under the entry

#### Scenario: Entry revealed during play
- **WHEN** the GM unhides an entry while a player has the journal page open
- **THEN** the entry appears on the player's page without a reload

#### Scenario: Removed from the campaign
- **WHEN** a player is removed from the campaign while they have its journal page open
- **THEN** the entries are taken off the page
