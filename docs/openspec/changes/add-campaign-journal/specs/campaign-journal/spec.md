# Spec Delta

## ADDED Requirements

### Requirement: Journal entries
The system SHALL keep a journal per campaign of entries with a title, plain text, an optional shared image and a hidden flag. Only those who manage the campaign (its owner, GMs and admins) SHALL create, edit, delete, hide and unhide entries. A new entry SHALL start hidden.

#### Scenario: GM writes an entry
- **WHEN** the GM creates an entry with a title and text
- **THEN** it is in the campaign's journal, hidden

#### Scenario: Player tries to edit an entry
- **WHEN** a member who does not manage the campaign creates, edits or deletes an entry
- **THEN** the request is refused

### Requirement: Entry visibility
The system SHALL show members the entries of their campaign that are not hidden, and SHALL NOT send a hidden entry, its image or its notes to anyone who does not manage the campaign. Users who are not members and do not manage the campaign SHALL NOT see its journal.

#### Scenario: Hidden entry
- **WHEN** a member who does not manage the campaign opens a journal with a hidden entry
- **THEN** the entry is not listed and can't be requested

#### Scenario: Outsider
- **WHEN** a user who is not in the campaign asks for its journal
- **THEN** the request is refused

### Requirement: Entry notes
The system SHALL let a member add notes to an entry they can see. The author SHALL choose whether a note is private or shared; a new note SHALL start private. A private note SHALL only be shown to its author and those who manage the campaign. Only the author SHALL edit a note; the author and those who manage the campaign SHALL be able to delete it.

#### Scenario: Private note
- **WHEN** a player adds a private note
- **THEN** other players don't see it, and the GM does

#### Scenario: Shared note
- **WHEN** a player shares a note
- **THEN** every member who sees the entry sees the note and its author

### Requirement: Journal page
The client SHALL provide a journal page per campaign, usable on a phone, that lists the entries the user may see with their notes, lets members write notes, and lets those who manage the campaign edit entries.

#### Scenario: Player takes a note
- **WHEN** a player opens the journal of their campaign and adds a note to an entry
- **THEN** the note is listed under the entry

#### Scenario: Entry revealed during play
- **WHEN** the GM unhides an entry while a player has the journal page open
- **THEN** the entry appears on the player's page without a reload
