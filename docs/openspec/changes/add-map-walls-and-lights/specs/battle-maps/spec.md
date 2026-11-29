# Spec Delta

## ADDED Requirements

### Requirement: Wall and light layers
The system SHALL read walls, doors, windows and lights from a battle map as layers.

#### Scenario: Map with walls
- **WHEN** a battle map declares a wall layer
- **THEN** the map loads and its walls are available to the features that use them

#### Scenario: Imported map keeps its walls
- **WHEN** the GM imports a Universal VTT map with walls and lights
- **THEN** the battle map file holds them
