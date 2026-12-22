# content-packs Specification

## Purpose

Lets folders of scenes and shared assets be dropped in next to the GM's own files, without names clashing.

## Requirements

### Requirement: Drop-in packs
The system SHALL read scenes and shared assets from every folder in the `packs` folder, next to the GM's own files, without a restart. A pack's folder name is its ID and consists of letters, digits, `-` and `_`; another name SHALL be reported as invalid.

#### Scenario: Add a pack
- **WHEN** the GM puts the folder `goblin-caves` with a scene in the `packs` folder
- **THEN** that scene is listed the next time scenes are listed

#### Scenario: Remove a pack
- **WHEN** the GM deletes the folder of a pack
- **THEN** its scenes and assets are no longer listed, and the GM's own files are unchanged

#### Scenario: Unusable folder name
- **WHEN** the `packs` folder holds a folder named `goblin caves`
- **THEN** its scenes are not listed and the GM view shows what is wrong with it

### Requirement: Pack resources have their own IDs
The system SHALL identify a scene of a pack by `<pack id>:<scene id>`. A file in a pack SHALL be able to refer to the pack's other files without naming the pack. A scene of a pack SHALL NOT belong to a campaign.

#### Scenario: Same name twice
- **WHEN** the pack `goblin-caves` and the GM's own files both have a scene `cave`
- **THEN** both are listed and can be activated, and each keeps its own saved state

#### Scenario: Campaign in a pack
- **WHEN** the file of a pack's scene names a campaign
- **THEN** the scene is loaded without one

### Requirement: Shared assets of packs
In the files of a pack, `shared:/<path>` SHALL mean the file in the pack's shared folder, or the file in the GM's shared folder when the pack has none. The GM's own files SHALL be able to refer to a pack's shared folder with `<pack id>:shared:/<path>`. A file in a pack SHALL NOT be able to refer to another pack.

#### Scenario: Both have the file
- **WHEN** a scene of a pack refers to `shared:/barrel.png` and the pack and the GM both have it
- **THEN** the pack's file is used

#### Scenario: Only the GM has the file
- **WHEN** a scene of a pack refers to `shared:/barrel.png` and only the GM's shared folder has it
- **THEN** the GM's file is used

#### Scenario: Use a pack's asset
- **WHEN** a scene of the GM refers to `goblin-caves:shared:/barrel.png`
- **THEN** the pack's file is used

#### Scenario: Another pack
- **WHEN** a file of a pack refers to another pack
- **THEN** the reference is refused

### Requirement: The GM view shows the pack
The GM view SHALL show for every scene and asset of a pack which pack it comes from.

#### Scenario: Scene list
- **WHEN** the GM opens the scene list with a pack installed
- **THEN** the pack's scenes are marked with the pack's ID
