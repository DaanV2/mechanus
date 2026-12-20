# Spec Delta

## ADDED Requirements

### Requirement: Drop-in packs
The system SHALL read scenes, tokens and shared assets from every folder in the `packs` folder, next to the GM's own files, without a restart.

#### Scenario: Add a pack
- **WHEN** the GM puts the folder `goblin-caves` with a scene in the `packs` folder
- **THEN** that scene is listed the next time scenes are listed

#### Scenario: Remove a pack
- **WHEN** the GM deletes the folder of a pack
- **THEN** its scenes, tokens and assets are no longer listed, and the GM's own files are unchanged

### Requirement: Pack resources have their own IDs
The system SHALL identify a resource of a pack by the ID of the pack and the ID of the resource together. A file in a pack SHALL be able to refer to the pack's other files without naming the pack.

#### Scenario: Same name twice
- **WHEN** the pack `goblin-caves` and the GM's own files both have a scene `cave`
- **THEN** both are listed and can be activated, and each keeps its own saved state

#### Scenario: Reference within a pack
- **WHEN** a scene of a pack refers to a token of the same pack by its plain ID
- **THEN** the pack's token is used, also when the GM has a token with that ID
