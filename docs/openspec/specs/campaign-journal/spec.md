# campaign-journal Specification

## Purpose

The journal of a campaign: the quests, clues and handouts the GM writes down, the notes players keep on them, and who sees what.

## Requirements

### Requirement: Journal entries
The system SHALL keep a journal per campaign of entries with a title, plain text, an optional shared image and a hidden flag. Only GMs SHALL create, edit, delete, hide and unhide entries. An entry SHALL be visible unless it is marked hidden.

#### Scenario: GM writes an entry
- **WHEN** the GM creates an entry with a title and text
- **THEN** the campaign's members see it

#### Scenario: Player tries to edit an entry
- **WHEN** a user who is not a GM creates, edits or deletes an entry
- **THEN** the request is refused

### Requirement: Entry visibility
The system SHALL show members the entries of their campaign that are not hidden, and SHALL NOT send a hidden entry, its image or its notes to anyone but a GM. Users who are not members of the campaign and not GMs SHALL NOT see its journal.

#### Scenario: Hidden entry
- **WHEN** a member who is not a GM opens a journal with a hidden entry
- **THEN** the entry is not listed and can't be requested

#### Scenario: Outsider
- **WHEN** a user who is not in the campaign asks for its journal
- **THEN** the request is refused

### Requirement: Entry notes
The system SHALL let a member add notes to an entry they can see. The author SHALL choose whether a note is private or shared; a new note SHALL start private. A private note SHALL only be shown to its author and GMs. Only the author SHALL edit a note; the author and GMs SHALL be able to delete it.

#### Scenario: Private note
- **WHEN** a player adds a private note
- **THEN** other players don't see it, and the GM does

#### Scenario: Shared note
- **WHEN** a player shares a note
- **THEN** every member who sees the entry sees the note and its author

### Requirement: Journal page
The client SHALL provide a journal page per campaign, usable on a phone, that lists the entries the user may see with their notes, lets members write notes, and lets GMs edit entries.

#### Scenario: Player takes a note
- **WHEN** a player opens the journal of their campaign and adds a note to an entry
- **THEN** the note is listed under the entry

#### Scenario: Entry revealed during play
- **WHEN** the GM unhides an entry while a player has the journal page open
- **THEN** the entry appears on the player's page without a reload
