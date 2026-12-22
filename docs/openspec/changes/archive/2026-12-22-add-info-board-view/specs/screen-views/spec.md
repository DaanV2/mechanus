# Spec Delta

## ADDED Requirements

### Requirement: Info board view
The client SHALL render an `infoboard` view that lists the titles of the journal entries of the scene's campaign that are not hidden, and shows the current handout's title, text and image. It SHALL NOT show notes or anything of a hidden entry.

#### Scenario: Entry revealed
- **WHEN** the GM unhides an entry while an info board is shown
- **THEN** the board lists it without a scene change

#### Scenario: Scene without a campaign
- **WHEN** a scene without a campaign shows an info board
- **THEN** the board is empty

### Requirement: Info board handout
The system SHALL show on info boards the entry the scene instruction names as handout, and SHALL let a GM show another entry or none during play. A hidden entry, or an entry of another campaign, SHALL NOT be shown.

#### Scenario: Handout from the scene
- **WHEN** a variant's info board instruction names a visible entry
- **THEN** the board shows that entry

#### Scenario: GM shows a handout
- **WHEN** the GM shows a visible entry on the info board
- **THEN** every info board of the active scene shows it

#### Scenario: Handout gets hidden
- **WHEN** the entry on the board is hidden
- **THEN** its title, text and image leave the board
