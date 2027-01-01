# Spec Delta

## Purpose

Lets the GM keep the turn order and round of a fight during play.

## ADDED Requirements

### Requirement: Initiative tracking
The system SHALL keep an initiative order from hand-entered values and track the current turn and round.

#### Scenario: Next turn
- **WHEN** the GM advances the turn on the last entity in the order
- **THEN** the round number increases and the first entity is current
