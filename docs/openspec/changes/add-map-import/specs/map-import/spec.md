# Spec Delta

## Purpose

Converts maps made in other tools into Mechanus battle map files so GMs can reuse existing maps.

## ADDED Requirements

### Requirement: Import Universal VTT
The system SHALL convert a Universal VTT (`.dd2vtt`) file into a battle map file with its image and grid settings.

#### Scenario: Import a dd2vtt
- **WHEN** the GM runs `mechanus maps import cave.dd2vtt`
- **THEN** a `*.map.json` and its image are written to the target scene folder

#### Scenario: Target scene
- **WHEN** the GM imports a map without naming a scene
- **THEN** the target scene is the one with the file's name without extension, whether or not it is configured yet
- **AND** `--scene` names another one

#### Scenario: Data a battle map can't hold
- **WHEN** the file has walls, doors, windows or lights
- **THEN** they are left out and the command lists what it left out

#### Scenario: Existing files
- **WHEN** the map file or its image already exists
- **THEN** the import fails and neither file is written or replaced

#### Scenario: Unusable input
- **WHEN** the file is too large, isn't a Universal VTT map, or a name would put files outside the scene folder
- **THEN** the import fails and no map or image is written

### Requirement: Import Dungeondraft
The system SHALL convert a Dungeondraft export into a battle map file.

#### Scenario: Import Dungeondraft
- **WHEN** the GM imports a Dungeondraft map
- **THEN** a battle map file with the map image and grid is created
