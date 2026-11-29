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

#### Scenario: File name that isn't a scene ID
- **WHEN** the GM imports `The Cave.dd2vtt` without naming a scene
- **THEN** the map goes to the scene `The-Cave` and the command says so

#### Scenario: Data a battle map can't hold
- **WHEN** the file has walls, doors, windows or lights
- **THEN** they are left out and the command lists what it left out

#### Scenario: Unusable input
- **WHEN** the file is too large, isn't a Universal VTT map, or a name would put files outside the scene folder
- **THEN** the import fails and nothing is written or removed

### Requirement: Existing files are kept unless asked
The system SHALL NOT replace or remove files of a scene unless the GM asks for it.

#### Scenario: Existing files
- **WHEN** the map file or its image already exists and neither `--force` nor `--clean-all` is given
- **THEN** the import fails, says which flags would allow it, and writes nothing

#### Scenario: Overwrite
- **WHEN** the GM imports with `--force`
- **THEN** the map file and image are overwritten and other files stay

#### Scenario: Clean import
- **WHEN** the GM imports with `--clean-all`
- **THEN** the scene's folder is emptied before the map and image are written
- **AND** the scene file and the shared folder stay

#### Scenario: Imported file inside the folder to clean
- **WHEN** `--clean-all` would remove the file being imported
- **THEN** the import fails and nothing is removed

### Requirement: Import Dungeondraft
The system SHALL convert a Dungeondraft map into a battle map file.

#### Scenario: Import Dungeondraft
- **WHEN** the GM imports a Dungeondraft map
- **THEN** a battle map file with the map image and grid is created
