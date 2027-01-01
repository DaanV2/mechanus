# game-primitives Specification

## Purpose

Gives the GM generic, system-agnostic tools to track entity resources and conditions during play.

## Requirements

### Requirement: Resource bars
The system SHALL let a campaign define resource bars (current / max) and show each entity's bars to everyone, its controlling players only, or the GM only, as configured per bar.

#### Scenario: Owner-only HP
- **WHEN** the `HP` bar is owner-only
- **THEN** only the controlling player and the GM see a character's HP

#### Scenario: Shared screen
- **WHEN** a screen that no single user is signed in to shows a scene
- **THEN** it receives no owner-only or GM-only bar values

### Requirement: Condition tags
The system SHALL let a campaign define condition tags with a built-in icon, and let them be attached to entities with an optional round counter.

#### Scenario: Counter runs out
- **WHEN** a condition with a 2-round counter is attached and the GM starts two new rounds
- **THEN** the condition is removed

### Requirement: Changing values
The system SHALL let the GM change any entity's bars and conditions, and let a player change the conditions, and the bars visible to them, of entities they control.

#### Scenario: Player lowers own HP
- **WHEN** a player changes the `HP` of an entity they control and the bar is owner-only
- **THEN** the new value is kept and shown to that player and the GM

#### Scenario: Other player's entity
- **WHEN** a player changes a value of an entity they do not control
- **THEN** the change is refused

### Requirement: Character values follow the character
The system SHALL keep the bars and conditions of an entity linked to a character with that character.

#### Scenario: Next scene
- **WHEN** a character with a lowered `HP` is placed in another scene of the campaign
- **THEN** the entity shows the lowered `HP`

### Requirement: Deleted definitions
The system SHALL drop the values of a bar or condition when its definition is deleted.

#### Scenario: Bar deleted
- **WHEN** the GM deletes the `HP` bar from the campaign
- **THEN** no entity shows `HP`
