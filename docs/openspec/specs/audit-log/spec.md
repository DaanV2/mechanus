# audit-log Specification

## Purpose

Lets a GM see afterwards who did what in a campaign.

## Requirements

### Requirement: Campaign audit log
The system SHALL keep a log per campaign, as files on the server, of who changed what and when: scene and variant
changes, the campaign starting and stopping to be played, messages of API tokens while it is played, and changes of the
campaign, its members, characters and journal entries. It SHALL NOT log journal notes or the text of entries.

#### Scenario: A prop sends a message
- **WHEN** an API token sends a message while a campaign is played
- **THEN** the audit log of that campaign lists the message with the name of the token

#### Scenario: A tool changes the scene
- **WHEN** an API token activates a scene over the event API
- **THEN** the audit log lists the scene with the name of the token

#### Scenario: The GM switches variant
- **WHEN** a GM switches the variant of the active scene
- **THEN** the audit log of the played campaign lists the scene and variant with the name of the GM

#### Scenario: Deleted content
- **WHEN** a character or journal entry is deleted
- **THEN** the audit log of its campaign lists the deletion with its name

#### Scenario: The log can't be written
- **WHEN** writing the log fails
- **THEN** the change is made all the same, and the failure is in the server log

### Requirement: Audit logs are kept
The system SHALL start a new file when a log file is full, and SHALL NOT remove log files, also not when the campaign is
deleted. The logs SHALL NOT be served by the app.

#### Scenario: A full file
- **WHEN** an entry doesn't fit in the newest file of a campaign
- **THEN** a new file named after the time is started and the older files stay

#### Scenario: Restart
- **WHEN** the server was restarted
- **THEN** entries are added to the newest file that has room
