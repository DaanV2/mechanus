# Spec Delta

## ADDED Requirements

### Requirement: Scrolling a handout
The system SHALL let a handout that does not fit on an info board be scrolled by a logged-in user, and on a paired touch screen whose touch mode is not `none` while touch screens are not locked. Each screen SHALL scroll on its own. Other screens SHALL cut the handout off.

#### Scenario: Read on a phone
- **WHEN** a player scrolls the handout on their own device
- **THEN** the other screens showing that info board do not move

#### Scenario: Locked
- **WHEN** the GM locks touch screens
- **THEN** a paired screen no longer scrolls and keeps its place

#### Scenario: TV without touch
- **WHEN** a paired screen without a touch screen shows a long handout
- **THEN** the text is cut off with an ellipsis
