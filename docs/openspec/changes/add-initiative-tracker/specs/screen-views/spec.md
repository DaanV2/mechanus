# Spec Delta

## ADDED Requirements

### Requirement: Initiative overlay
The system SHALL support an `initiative` overlay showing the initiative order with the current turn highlighted.

#### Scenario: Turn advances
- **WHEN** the GM advances the turn
- **THEN** the overlay highlights the new current entity

### Requirement: Initiative on the info board
The system SHALL show the initiative order, with the current turn highlighted, on info board views, without hidden entities.

#### Scenario: Combat starts
- **WHEN** an initiative order exists while an info board is shown
- **THEN** the board shows the order and whose turn it is
