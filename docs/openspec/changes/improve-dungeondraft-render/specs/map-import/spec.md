# Spec Delta

## ADDED Requirements

### Requirement: Draw the rest of a Dungeondraft map
The system SHALL convert the cave drawings, tiles, paths, roofs, water, texts, shadows and building wear of a Dungeondraft map instead of leaving them out.

#### Scenario: Cave and tiles
- **WHEN** the GM imports a Dungeondraft map with cave drawings or tiles
- **THEN** they are part of the battle map and not listed as left out

#### Scenario: Roofs
- **WHEN** the GM imports a Dungeondraft map with roofs
- **THEN** the roofs are in the battle map and can be hidden
