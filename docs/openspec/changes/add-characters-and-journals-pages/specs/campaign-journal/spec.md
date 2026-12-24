# Spec Delta

## MODIFIED Requirements

### Requirement: Character journals
The client SHALL present for each character the notes written by the character's player under the entries of the character's campaign, showing only what the user may see in the campaign journal. Entries without such a note SHALL be left out. Characters of the same player in a campaign therefore share their notes. The character's player SHALL be able to add a note to a listed entry there; nobody else SHALL be offered to.

#### Scenario: Reading a character journal
- **WHEN** a member opens the journal of a character whose player has a shared note
- **THEN** the entry is shown with that note, without the notes of others

#### Scenario: Private notes of another player
- **WHEN** a member who is not a GM opens the journal of another player's character
- **THEN** that player's private notes are not shown

#### Scenario: Add a note
- **WHEN** a player adds a note to an entry on their own character journal
- **THEN** the note is listed there and on the campaign journal, private unless they share it

#### Scenario: Someone else's character journal
- **WHEN** a member or GM opens the journal of another player's character
- **THEN** no form to add a note is offered
