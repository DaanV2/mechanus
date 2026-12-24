# Spec Delta

## ADDED Requirements

### Requirement: Character journal
The client SHALL provide a journal page per character, usable on a phone, showing the journal entries of the character's campaign that have a note written by the character's player, with those notes. What the viewer may see SHALL be the same as on the campaign journal. The viewer SHALL be able to edit and delete the listed notes where they may on the campaign journal. The character's player SHALL also be able to add a note to a listed entry.

#### Scenario: Player reads their character journal
- **WHEN** a player who wrote notes on two of five entries opens their character's journal
- **THEN** those two entries are listed with the player's notes, and no notes of others

#### Scenario: Two characters of one player
- **WHEN** a player has two characters in a campaign
- **THEN** both character journals show the same notes

#### Scenario: Another member looks
- **WHEN** a member who is not a GM opens another player's character journal
- **THEN** only that player's shared notes on entries the member sees are listed

#### Scenario: Player left the campaign
- **WHEN** the character's player has left the campaign
- **THEN** GMs still see all of that player's notes on the character journal, members still see the shared ones, and the player who left can't open it

#### Scenario: Entry hidden later
- **WHEN** the GM hides an entry the player noted
- **THEN** it leaves the character journal for members, and GMs still see it there

#### Scenario: Add a note
- **WHEN** a player adds a note to an entry on their own character journal
- **THEN** the note is listed there and on the campaign journal, private unless they share it

#### Scenario: GM on a player's character journal
- **WHEN** a GM opens a player's character journal
- **THEN** their private notes are listed, the GM can delete them, and no form to add a note is offered

#### Scenario: Nothing noted
- **WHEN** the viewer may see no note of the character's player
- **THEN** the page says there are no notes and links to the campaign journal

### Requirement: Journals page
The client SHALL provide a page, usable on a phone, on which the user picks one of the campaigns they may see. For the picked campaign it SHALL link the campaign journal, and the journal of every character of the campaign that has at least one note the user may see.

#### Scenario: Pick a campaign
- **WHEN** a member picks a campaign where one of two characters' players wrote a shared note
- **THEN** the campaign journal and that character's journal are linked, and the other character is not

#### Scenario: Only private notes
- **WHEN** another player's notes are all private
- **THEN** a member who is not a GM sees no link to that player's character journal, and a GM does

#### Scenario: Note shared during play
- **WHEN** a player shares a note while another member has the Journals page open
- **THEN** the character journal link appears without a reload

#### Scenario: Player without a character
- **WHEN** a member without a character writes a shared note
- **THEN** it is on the campaign journal and adds no character journal
