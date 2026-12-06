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
The system SHALL convert a Dungeondraft map (`.dungeondraft_map`) into a battle map file whose layers refer to textures ported from Dungeondraft.

#### Scenario: Import Dungeondraft
- **WHEN** the GM imports a Dungeondraft map and the textures it uses are ported
- **THEN** a battle map file with the grid and layers for its terrain, floors, walls, doors and props is written to the target scene folder, without an image
- **AND** each layer refers to a texture in `shared:/dungeondraft/`
- **AND** the grid size matches the Universal VTT export of the same map

#### Scenario: Textures not ported
- **WHEN** the map uses textures that are not in `shared/dungeondraft/`
- **THEN** the battle map is written in full, with a flat colour for each missing floor, wall or terrain texture and without the props and doors whose texture is missing
- **AND** the command lists the missing textures, exits with an error, and says to run `mechanus maps import-assets` and import again with `--force`
- **AND** a warning in the log names every missing asset path, so it can be uploaded to the shared assets by hand

#### Scenario: Data not converted
- **WHEN** the map has lights, texts, paths, cave drawings, tiles, shadows or building wear
- **THEN** they are left out and the command lists what it left out

#### Scenario: Roofs
- **WHEN** the map has roofs
- **THEN** they are polygon layers above all others, in the layer group `roofs` that starts hidden

#### Scenario: Unknown format version
- **WHEN** the file's `world.format` is not a version the system knows
- **THEN** the import fails and nothing is written or removed

### Requirement: Port Dungeondraft textures
The system SHALL copy the default textures of a Dungeondraft installation into the shared assets folder.

#### Scenario: Port the textures
- **WHEN** the GM runs `mechanus maps import-assets`, optionally with the installation folder
- **THEN** each texture under `res://textures/` of `Dungeondraft.pck` is written as PNG to `shared/dungeondraft/` with the same path
- **AND** the command reports how many were written

#### Scenario: Installation not found
- **WHEN** no `Dungeondraft.pck` is in the given or default folder
- **THEN** the command fails, says where it looked, and suggests passing the folder

#### Scenario: Not redistributed
- **WHEN** the system is built or released
- **THEN** it contains no Dungeondraft textures; they only ever come from the user's own installation
