# Spec Delta

## ADDED Requirements

### Requirement: Initiative overlay
The system SHALL support an `initiative` overlay showing the initiative order with the current turn highlighted.

#### Scenario: Turn advances
- **WHEN** the GM advances the turn
- **THEN** the overlay highlights the new current entity

### Requirement: Entity overlay on all views
The system SHALL support the `entities` overlay, with portraits, on every view kind, not only battle maps.

#### Scenario: Scenery with entities
- **WHEN** a scenery instruction enables the `entities` overlay
- **THEN** portraits and names of visible entities are shown over the scenery

### Requirement: Initiative on the info board
The system SHALL show the initiative order, with the current turn highlighted, on info board views, without hidden entities.

#### Scenario: Combat starts
- **WHEN** an initiative order exists while an info board is shown
- **THEN** the board shows the order and whose turn it is
